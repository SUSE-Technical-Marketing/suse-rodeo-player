// Package runner takes a student through a track's chapters.
//
//   - The track's own setup, for the lab as a whole, comes before the first
//     chapter's, once: Prepare. Its cleanup is for whoever takes the lab down.
//   - Entering a chapter runs its setup. Until that passes, Check refuses.
//   - A setup that passed on a machine never runs there again. A retry goes on
//     with the machine where it failed.
//   - Check runs the check script. When it passes the chapter is complete: its
//     cleanup runs (a failure is recorded, the move still happens), then the
//     setup of the next one.
//   - A chapter without a check has Next instead, never an invented success.
//   - Skip runs, for every chapter before the target, what the student did not:
//     setup, solve and cleanup. A failing setup or solve stops it there.
//
// A chapter can have such a script for several of the lab's machines. They run
// one after another in the order of the machines' names, as on Instruqt, and all
// of them must pass.
//
// Those of the lab host run in their chapter's folder with an environment of their own: PATH
// with the `agent` and `fail-message` commands first, HOME, KUBECONFIG, where the
// variables are and what the configuration adds; see environment.go. Those of
// other machines run there; see remote.go.
// Nothing here writes a script's output to disk, because scripts print passwords.
// The last of each stays in memory, see logs.go.
//
// One move at a time: the caller sees to that. Running may be called meanwhile.
package runner

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/config"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/track"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/vars"
)

// WholeTrack stands for a chapter's index where a script is the track's own.
const WholeTrack = -1

// sandboxID is what a track calls the lab's own name.
const sandboxID = "_SANDBOX_ID"

const (
	scriptTimeout = 30 * time.Minute // setup, solve and cleanup
	maxOutput     = 64 * 1024
	systemPath    = "/usr/local/sbin:/usr/local/bin:/usr/sbin:/usr/bin:/sbin:/bin"
	// xOK is access(2)'s X_OK.
	xOK = 1
)

// RefusedError is a move that makes no sense now, with the reason for the student.
type RefusedError string

func (e RefusedError) Error() string { return string(e) }

// Script is what one script did.
type Script struct {
	Chapter  int
	Machine  string // as the track calls it
	Kind     track.Kind
	Exit     int
	Output   string
	TimedOut bool
	Took     time.Duration
}

// OK reports whether the script passed.
func (s *Script) OK() bool { return s.Exit == 0 && !s.TimedOut }

// Run is one kind of script on every machine that has it.
type Run []*Script

// Failed is the first script that did not pass, or nil.
func (r Run) Failed() *Script {
	for _, s := range r {
		if !s.OK() {
			return s
		}
	}
	return nil
}

// OK reports whether all passed. No scripts pass too.
func (r Run) OK() bool { return r.Failed() == nil }

// Move is what entering, Check, Next or Skip did, script by script.
type Move struct {
	OK      bool
	Message string
	Scripts Run
}

func (m *Move) add(r Run) Run {
	m.Scripts = append(m.Scripts, r...)
	return r
}

func (m *Move) stop(message string) *Move {
	m.OK, m.Message = false, message
	return m
}

// Position is the student's place in the track.
type Position struct {
	// Lab tells one run of a lab from the next at the same address: browsers
	// remember things about it.
	Lab       string
	Current   int
	Entered   bool
	Completed []int
	Skipped   []int
	// Prepared is whether the track's own setup passed, or there is none.
	Prepared bool
	// Machines are those with a setup of the track itself, in their order.
	Machines []MachineSetup
	// Stuck is whether the current chapter's setup failed, or was cut off.
	Stuck bool
}

// MachineSetup is how the track's own setup went on one machine.
type MachineSetup struct {
	Name string
	// Done and Failed are both false before and while it runs. One that was cut
	// off is neither, and Started.
	Started, Done, Failed bool
}

// Running is the script at work.
type Running struct {
	Chapter int        `json:"chapter"`
	Kind    track.Kind `json:"kind"`
}

// Runner is one lab's progress through one track.
type Runner struct {
	Chapters []track.Chapter

	whole        *track.Chapter // the track's own scripts
	cfg          *config.Config
	ssh          string
	stateDir     string
	varsFile     string
	env          []string
	checkTimeout time.Duration
	maxOutput    int
	state        state

	// Changed, if any, is called when Position has news in the middle of a move.
	Changed func()

	mu      sync.Mutex
	running *Running
	logs    []*Log
}

// New loads the track and the lab's progress. Its files go in stateDir, so that
// a track test can keep its own beside the student's.
func New(c *config.Config, stateDir string) (*Runner, error) {
	chapters, err := track.Load(c.TrackDir, !c.Track)
	if err != nil {
		return nil, err
	}
	for i := range chapters {
		if err := checkMachines(c, &chapters[i]); err != nil {
			return nil, err
		}
	}
	whole, err := track.LoadScripts(c.TrackDir)
	if err != nil {
		return nil, err
	}
	if c.TrackScripts {
		if err := checkMachines(c, whole); err != nil {
			return nil, err
		}
	} else {
		whole.Scripts = nil
	}
	r := &Runner{
		Chapters: chapters, whole: whole, cfg: c, ssh: "ssh", stateDir: stateDir, varsFile: filepath.Join(stateDir, "vars.json"),
		checkTimeout: time.Duration(c.CheckTimeout) * time.Second, maxOutput: maxOutput,
	}
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return nil, err
	}
	if err := os.Chmod(stateDir, 0o700); err != nil { //nolint:gosec // a folder needs x
		return nil, err
	}
	if err := r.installCommands(); err != nil {
		return nil, err
	}
	r.env = []string{"PATH=" + systemPath, "HOME=" + c.Home, "RODEO_PLAYER_FAILED=" + r.failedFile()}
	own := map[string]string{"HOME": c.Home, vars.EnvFile: r.varsFile, vars.EnvMachine: c.Host, "RODEO_PLAYER_FAILED": r.failedFile()}
	if c.Kubeconfig != "" {
		own["KUBECONFIG"] = c.Kubeconfig
	}
	if err := vars.WriteFile(r.starterFile(), []byte(r.starter(c.Environment, own))); err != nil {
		return nil, err
	}
	dirs := make([]string, len(chapters))
	for i, ch := range chapters {
		dirs[i] = ch.Dir
	}
	r.state, err = loadState(r.stateFile(), dirs)
	return r, err
}

// checkMachines makes sure that the lab has every machine the chapter names. A
// check for one it does not have would never run, and so never fail.
func checkMachines(c *config.Config, ch *track.Chapter) error {
	for _, scripts := range ch.Scripts {
		for _, s := range scripts {
			if err := c.CheckScript(s.Machine); err != nil {
				return fmt.Errorf("%s: %w", s.Path, err)
			}
		}
	}
	for _, t := range ch.Tabs {
		if err := c.CheckTab(t.Type, t.Machine()); err != nil {
			return fmt.Errorf("%s: tab %q: %w", ch.Dir, t.Title, err)
		}
	}
	return nil
}

// failedFile is there once the script of the lab host called fail-message.
func (r *Runner) failedFile() string { return filepath.Join(r.stateDir, "failed") }

// starterFile has the lab host's starter.
func (r *Runner) starterFile() string { return filepath.Join(r.stateDir, "start") }

func (r *Runner) stateFile() string { return filepath.Join(r.stateDir, "state.json") }

// Keep writes the student's place down, for a lab that nobody has been in yet.
func (r *Runner) Keep() error { return r.save() }

func (r *Runner) save() error { return r.state.save(r.stateFile()) }

// installCommands puts the scripts' commands in the state folder: `agent`, which
// is this program again, and `fail-message`.
func (r *Runner) installCommands() error {
	self, err := os.Executable()
	if err != nil {
		return err
	}
	bin := filepath.Join(r.stateDir, "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		return err
	}
	shim := fmt.Sprintf("#!/bin/sh\nexec '%s' agent \"$@\"\n", strings.ReplaceAll(self, "'", `'\''`))
	for name, text := range map[string]string{"agent": shim, "fail-message": failMessage} {
		path := filepath.Join(bin, name)
		if err := os.WriteFile(path, []byte(text), 0o700); err != nil { //nolint:gosec // it is run
			return err
		}
		if err := os.Chmod(path, 0o700); err != nil { //nolint:gosec // it is run
			return err
		}
	}
	return nil
}

// Position is a copy of the student's place.
func (r *Runner) Position() Position {
	p := Position{
		Lab: r.state.Lab, Current: r.state.Current, Entered: r.state.entered(),
		Completed: slices.Clone(r.state.Completed), Skipped: slices.Clone(r.state.Skipped), Prepared: r.prepared(),
	}
	if len(r.Chapters) > 0 {
		p.Stuck = !p.Entered && r.state.stuck(r.Chapters[r.state.Current].Dir)
	}
	for _, s := range inOrder(r.whole.Scripts[track.Setup]) {
		how := r.state.SetUp[r.whole.Dir][s.Machine]
		p.Machines = append(p.Machines, MachineSetup{s.Machine, how == started, how == passed || r.state.Prepared, how == failed})
	}
	return p
}

func (r *Runner) changed() {
	if r.Changed != nil {
		r.Changed()
	}
}

// inOrder gives scripts in the order that they run in.
func inOrder(scripts []track.Script) []track.Script {
	return slices.SortedFunc(slices.Values(scripts), func(a, b track.Script) int { return strings.Compare(a.Machine, b.Machine) })
}

// Running is the script at work, or nil.
func (r *Runner) Running() *Running {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.running
}

func (r *Runner) setRunning(s *Running) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.running = s
}

// Variables are the values the guide can show, for vars.Get.
func (r *Runner) Variables() (map[string]string, error) {
	values, err := vars.Read(r.varsFile)
	if err != nil {
		return nil, err
	}
	if _, set := values[sandboxID]; !set && r.cfg.SandboxID != "" {
		values[sandboxID] = r.cfg.SandboxID
	}
	return values, nil
}

// SetVariables adds values for all machines.
func (r *Runner) SetVariables(values map[string]string) error {
	return vars.Set(r.varsFile, "", values)
}

// lookup gives the variables as the track asks for them, by machine and name.
func (r *Runner) lookup() (func(hostname, key string) (string, bool), error) {
	values, err := r.Variables()
	if err != nil {
		return nil, err
	}
	return func(hostname, key string) (string, bool) {
		if r.cfg.Local(hostname) {
			hostname = r.cfg.Host
		}
		return vars.Get(values, hostname, key)
	}, nil
}

// Credential is a sign-in to one of the lab's products.
type Credential struct {
	Label    string `json:"label"`
	User     string `json:"user"`
	Password string `json:"password"`
}

// Credentials are the sign-ins that scripts have set so far. One that is not
// complete yet is left out: half of it is no use to the student.
func (r *Runner) Credentials() ([]Credential, error) {
	value, err := r.lookup()
	if err != nil {
		return nil, err
	}
	var list []Credential
	for _, v := range r.cfg.CredentialVariables {
		user, _ := value(v.Machine, v.User)
		password, _ := value(v.Machine, v.Password)
		if user != "" && password != "" {
			list = append(list, Credential{Label: v.Label, User: user, Password: password})
		}
	}
	return list, nil
}

// Render gives a chapter's text for the page. It may be one in another language.
func (r *Runner) Render(chapter *track.Chapter) (string, error) {
	value, err := r.lookup()
	if err != nil {
		return "", err
	}
	return track.Render(chapter.Body, value, r.cfg.TabURL), nil
}

// chapter gives the chapter with that index, or the track's own scripts.
func (r *Runner) chapter(index int) *track.Chapter {
	if index == WholeTrack {
		return r.whole
	}
	return &r.Chapters[index]
}

// scripts runs a chapter's scripts of one kind, a machine at a time, up to
// the first that fails. It returns none when there are none.
func (r *Runner) scripts(chapter int, kind track.Kind) (Run, error) {
	return r.runAll(chapter, kind, r.chapter(chapter).Scripts[kind], nil)
}

// setup runs a chapter's setup on the machines where it did not pass yet. How
// each one goes is written down at once: a restart does not lose it.
func (r *Runner) setup(chapter int) (Run, error) {
	c := r.chapter(chapter)
	todo := slices.DeleteFunc(slices.Clone(c.Scripts[track.Setup]), func(s track.Script) bool { return r.state.SetUp[c.Dir][s.Machine] == passed })
	return r.runAll(chapter, track.Setup, todo, func(machine string, how outcome) error {
		r.state.setUp(c.Dir, machine, how)
		if chapter == WholeTrack {
			r.changed()
		}
		return r.save()
	})
}

// runAll runs these scripts of a chapter. It tells note, if any, about each one
// when it starts and when it has ended.
func (r *Runner) runAll(chapter int, kind track.Kind, todo []track.Script, note func(machine string, how outcome) error) (Run, error) {
	if len(todo) == 0 {
		return nil, nil
	}
	if note == nil {
		note = func(string, outcome) error { return nil }
	}
	c := r.chapter(chapter)
	r.setRunning(&Running{chapter, kind})
	defer r.setRunning(nil)
	timeout := scriptTimeout
	if kind == track.Check {
		timeout = r.checkTimeout
	}
	var done Run
	var errs []error
	for _, s := range inOrder(todo) {
		if err := note(s.Machine, started); err != nil {
			return done, err // what is not written down could run twice
		}
		log := r.openLog(chapter, kind, s.Machine)
		res, err := r.script(s, c.Path, timeout, log.output)
		how := failed
		if err != nil {
			log.close(nil, err)
			errs = append(errs, fmt.Errorf("%s-%s of %s: %w", kind, s.Machine, c.Dir, err))
		} else {
			if res.timedOut {
				res.output += fmt.Sprintf("\n[rodeo player] %s timed out after %gs and was killed\n", kind, timeout.Seconds())
			}
			ran := &Script{chapter, s.Machine, kind, res.code, res.output, res.timedOut, res.took}
			log.close(ran, nil)
			done, errs = append(done, ran), append(errs, r.record(ran))
			if ran.OK() {
				how = passed
			}
		}
		errs = append(errs, note(s.Machine, how))
		if kind != track.Cleanup && (err != nil || !done.OK()) {
			break // what comes next may need it; a cleanup does what it can
		}
	}
	return done, errors.Join(errs...)
}

// script runs one script where it belongs.
func (r *Runner) script(s track.Script, dir string, timeout time.Duration, output *tail) (result, error) {
	if m, other := r.cfg.Machines[s.Machine]; other {
		return r.runRemote(m, s, timeout, output)
	}
	argv := []string{"/bin/bash", s.Path}
	if syscall.Access(s.Path, xOK) == nil && hasInterpreter(s.Path) {
		argv = argv[1:]
	}
	if err := os.Remove(r.failedFile()); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return result{}, err
	}
	argv = append([]string{"/bin/bash", r.starterFile()}, argv...)
	res, err := run(argv, dir, r.env, timeout, output)
	if _, failed := os.Stat(r.failedFile()); failed == nil && res.code == 0 {
		res.code = 1
	}
	return res, err
}

// hasInterpreter reports whether the script says what runs it.
func hasInterpreter(path string) bool {
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return false
	}
	defer f.Close() //nolint:errcheck // only read
	start := make([]byte, 2)
	_, err = io.ReadFull(f, start)
	return err == nil && string(start) == "#!"
}

// record notes that a script ran and how it ended, never what it said.
func (r *Runner) record(s *Script) error {
	line, err := json.Marshal(map[string]any{
		"ts": float64(time.Now().UnixMilli()) / 1000, "chapter": r.chapter(s.Chapter).Dir, "kind": s.Kind, "machine": s.Machine,
		"exit": s.Exit, "timed_out": s.TimedOut, "seconds": math.Round(s.Took.Seconds()*100) / 100,
	})
	if err != nil {
		return err
	}
	f, err := os.OpenFile(filepath.Join(r.stateDir, "history.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	_, err = f.Write(append(line, '\n'))
	return errors.Join(err, f.Close())
}

func (r *Runner) prepared() bool { return r.state.Prepared || !r.whole.Has(track.Setup) }

// Untouched reports whether the track's own setup still has to run, and nothing
// went wrong with it before: then it can start without anyone asking.
func (r *Runner) Untouched() bool { return !r.prepared() && !r.state.stuck(r.whole.Dir) }

// Prepare runs the track's own setup, or what is left of it after a failure.
func (r *Runner) Prepare() (*Move, error) {
	m := &Move{}
	var err error
	m.OK, err = r.prepare(m)
	return m, err
}

// prepare runs the track's own setup unless it passed before. The chapters
// count on it, so without it there is no way in.
func (r *Runner) prepare(m *Move) (bool, error) {
	if r.prepared() {
		return true, nil
	}
	setup, err := r.setup(WholeTrack)
	if err != nil {
		return false, err
	}
	if !m.add(setup).OK() {
		m.stop("the lab's setup failed; retry it first")
		return false, nil
	}
	r.state.Prepared = true
	r.changed()
	return true, r.save()
}

// Cleanup runs the track's own cleanup. What it cleans up is gone after that:
// it is for the end of the lab, not of the last chapter.
func (r *Runner) Cleanup() (Run, error) { return r.scripts(WholeTrack, track.Cleanup) }

// Enter runs the current chapter's setup, or what is left of it after a failure.
func (r *Runner) Enter() (*Move, error) {
	m := &Move{}
	if r.state.entered() {
		m.OK = true
		return m, nil
	}
	if ready, err := r.prepare(m); !ready || err != nil {
		return m, err
	}
	return r.enter(m)
}

func (r *Runner) enter(m *Move) (*Move, error) {
	setup, err := r.setup(r.state.Current)
	if err != nil {
		return nil, err
	}
	m.OK = m.add(setup).OK()
	if m.OK {
		r.state.enter(r.state.Current)
	} else {
		m.stop("setup failed; retry before checking")
	}
	return m, r.save()
}

// Check runs the check, and moves on when it passes.
func (r *Runner) Check() (*Move, error) {
	if !r.state.entered() {
		return nil, RefusedError("the chapter setup has not passed yet; run enter() first")
	}
	if !r.Chapters[r.state.Current].Has(track.Check) {
		return nil, RefusedError("this chapter has no check; use next()")
	}
	check, err := r.scripts(r.state.Current, track.Check)
	if err != nil {
		return nil, err
	}
	m := &Move{}
	if !m.add(check).OK() {
		return m.stop("check failed"), nil
	}
	return r.advance(m)
}

// Next moves on from a chapter that has no check.
func (r *Runner) Next() (*Move, error) {
	if !r.state.entered() {
		return nil, RefusedError("the chapter setup has not passed yet; run enter() first")
	}
	if r.Chapters[r.state.Current].Has(track.Check) {
		return nil, RefusedError("this chapter has a check; use check()")
	}
	return r.advance(&Move{})
}

// advance completes the current chapter and enters the next.
func (r *Runner) advance(m *Move) (*Move, error) {
	here := r.state.Current
	cleanup, err := r.scripts(here, track.Cleanup)
	if err != nil {
		return nil, err
	}
	m.add(cleanup) // the move happens even when it failed
	r.state.complete(here, false)
	if here+1 == len(r.Chapters) {
		m.OK, m.Message = true, "track complete"
		return m, r.save()
	}
	return r.arrive(m, here+1)
}

// arrive enters the chapter after a move. The student can read it while its
// setup runs, and what came before counts whatever becomes of that.
func (r *Runner) arrive(m *Move, chapter int) (*Move, error) {
	r.state.Current, r.state.Entered = chapter, nil
	if err := r.save(); err != nil {
		return nil, err
	}
	r.changed()
	return r.enter(m)
}

// Skip solves every chapter before target and enters that one. A chapter's setup
// is never left out: later chapters must find the lab as the track built it.
func (r *Runner) Skip(target int) (*Move, error) {
	from := r.state.Current
	if target <= from || target >= len(r.Chapters) {
		return nil, RefusedError(fmt.Sprintf("skip goes forward only: %d -> %d", from, target))
	}
	m := &Move{}
	if ready, err := r.prepare(m); !ready || err != nil {
		return m, err
	}
	for i := from; i < target; i++ {
		r.state.Current = i
		if !r.state.entered() {
			setup, err := r.setup(i)
			if err != nil {
				return nil, err
			}
			if !m.add(setup).OK() {
				return m.stop("setup failed in " + r.Chapters[i].Dir), r.save()
			}
			r.state.enter(i)
		}
		solve, err := r.scripts(i, track.Solve)
		if err != nil {
			return nil, errors.Join(err, r.save())
		}
		if !m.add(solve).OK() {
			return m.stop("solve failed in " + r.Chapters[i].Dir), r.save()
		}
		cleanup, err := r.scripts(i, track.Cleanup)
		if err != nil {
			return nil, errors.Join(err, r.save())
		}
		m.add(cleanup) // the move happens even when it failed
		r.state.complete(i, true)
	}
	return r.arrive(m, target)
}
