// Package runner takes a student through a track's chapters.
//
//   - Entering a chapter runs its setup. Until that passes, Check refuses.
//   - Check runs the check script. When it passes the chapter is complete: its
//     cleanup runs (a failure is recorded, the move still happens), then the
//     setup of the next one.
//   - A chapter without a check has Next instead, never an invented success.
//   - Skip runs, for every chapter before the target, what the student did not:
//     setup, solve and cleanup. A failing setup or solve stops it there.
//
// Scripts run in their chapter's folder with an environment of their own: PATH
// with the `agent` command first, HOME, KUBECONFIG and where the variables are.
// Nothing here writes a script's output to disk, because scripts print passwords.
//
// One move at a time: the caller sees to that. Running may be called meanwhile.
package runner

import (
	"encoding/json"
	"errors"
	"fmt"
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
	Kind     track.Kind
	Exit     int
	Output   string
	TimedOut bool
	Took     time.Duration
}

// OK reports whether the script passed. A chapter without the script passes too.
func (s *Script) OK() bool { return s == nil || (s.Exit == 0 && !s.TimedOut) }

// Move is what entering, Check, Next or Skip did, script by script.
type Move struct {
	OK      bool
	Message string
	Scripts []*Script
}

func (m *Move) add(s *Script) *Script {
	if s != nil {
		m.Scripts = append(m.Scripts, s)
	}
	return s
}

func (m *Move) stop(message string) *Move {
	m.OK, m.Message = false, message
	return m
}

// Position is the student's place in the track.
type Position struct {
	Current   int
	Entered   bool
	Completed []int
	Skipped   []int
}

// Running is the script at work.
type Running struct {
	Chapter int        `json:"chapter"`
	Kind    track.Kind `json:"kind"`
}

// Runner is one lab's progress through one track.
type Runner struct {
	Chapters []track.Chapter

	stateDir     string
	varsFile     string
	sandboxID    string
	env          []string
	checkTimeout time.Duration
	maxOutput    int
	state        state

	mu      sync.Mutex
	running *Running
}

// New loads the track and the lab's progress. Its files go in stateDir, so that
// a track test can keep its own beside the student's.
func New(c *config.Config, stateDir string) (*Runner, error) {
	chapters, err := track.Load(c.TrackDir, c.Host, !c.Track)
	if err != nil {
		return nil, err
	}
	r := &Runner{
		Chapters: chapters, stateDir: stateDir, varsFile: filepath.Join(stateDir, "vars.json"),
		sandboxID: c.SandboxID, checkTimeout: time.Duration(c.CheckTimeout) * time.Second, maxOutput: maxOutput,
	}
	if err := os.MkdirAll(stateDir, 0o700); err != nil {
		return nil, err
	}
	if err := os.Chmod(stateDir, 0o700); err != nil { //nolint:gosec // a folder needs x
		return nil, err
	}
	bin, err := r.installAgent()
	if err != nil {
		return nil, err
	}
	r.env = []string{"PATH=" + bin + ":" + systemPath, "HOME=" + c.Home, "LANG=C.UTF-8", vars.EnvFile + "=" + r.varsFile}
	if c.Kubeconfig != "" {
		r.env = append(r.env, "KUBECONFIG="+c.Kubeconfig)
	}
	dirs := make([]string, len(chapters))
	for i, ch := range chapters {
		dirs[i] = ch.Dir
	}
	r.state, err = loadState(r.stateFile(), dirs)
	return r, err
}

func (r *Runner) stateFile() string { return filepath.Join(r.stateDir, "state.json") }
func (r *Runner) save() error       { return r.state.save(r.stateFile()) }

// installAgent puts an `agent` command in the state folder: this program again.
func (r *Runner) installAgent() (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	bin := filepath.Join(r.stateDir, "bin")
	if err := os.MkdirAll(bin, 0o700); err != nil {
		return "", err
	}
	shim := fmt.Sprintf("#!/bin/sh\nexec '%s' agent \"$@\"\n", strings.ReplaceAll(self, "'", `'\''`))
	path := filepath.Join(bin, "agent")
	if err := os.WriteFile(path, []byte(shim), 0o700); err != nil { //nolint:gosec // it is run
		return "", err
	}
	return bin, os.Chmod(path, 0o700) //nolint:gosec // it is run
}

// Position is a copy of the student's place.
func (r *Runner) Position() Position {
	return Position{r.state.Current, r.state.entered(), slices.Clone(r.state.Completed), slices.Clone(r.state.Skipped)}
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

// Variables are the values the guide can show.
func (r *Runner) Variables() (map[string]string, error) {
	values, err := vars.Read(r.varsFile)
	if err != nil {
		return nil, err
	}
	if _, set := values["_SANDBOX_ID"]; !set && r.sandboxID != "" {
		values["_SANDBOX_ID"] = r.sandboxID
	}
	return values, nil
}

// SetVariables adds values, as the chapters' `agent variable set` does.
func (r *Runner) SetVariables(values map[string]string) error { return vars.Set(r.varsFile, values) }

// Render gives a chapter's text for the page. urls maps a tab's port to its address.
func (r *Runner) Render(chapter int, urls map[string]string) (string, error) {
	values, err := r.Variables()
	if err != nil {
		return "", err
	}
	return track.Render(r.Chapters[chapter].Body, values, urls), nil
}

// script runs one of a chapter's scripts. It returns nil when there is none.
func (r *Runner) script(chapter int, kind track.Kind) (*Script, error) {
	c := &r.Chapters[chapter]
	if !c.Has(kind) {
		return nil, nil //nolint:nilnil // a nil *Script is one that passed
	}
	argv := []string{"/bin/bash", c.Scripts[kind]}
	if syscall.Access(c.Scripts[kind], xOK) == nil {
		argv = argv[1:]
	}
	timeout := scriptTimeout
	if kind == track.Check {
		timeout = r.checkTimeout
	}
	r.setRunning(&Running{chapter, kind})
	defer r.setRunning(nil)
	res, err := run(argv, c.Path, r.env, timeout, r.maxOutput)
	if err != nil {
		return nil, fmt.Errorf("%s of %s: %w", kind, c.Dir, err)
	}
	if res.timedOut {
		res.output += fmt.Sprintf("\n[rodeo player] %s timed out after %gs and was killed\n", kind, timeout.Seconds())
	}
	s := &Script{chapter, kind, res.code, res.output, res.timedOut, res.took}
	return s, r.record(s)
}

// record notes that a script ran and how it ended, never what it said.
func (r *Runner) record(s *Script) error {
	line, err := json.Marshal(map[string]any{
		"ts": float64(time.Now().UnixMilli()) / 1000, "chapter": r.Chapters[s.Chapter].Dir, "kind": s.Kind,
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

// Enter runs the current chapter's setup, for the first time or once more.
func (r *Runner) Enter() (*Move, error) { return r.enter(&Move{}) }

func (r *Runner) enter(m *Move) (*Move, error) {
	setup, err := r.script(r.state.Current, track.Setup)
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
	check, err := r.script(r.state.Current, track.Check)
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
	cleanup, err := r.script(here, track.Cleanup)
	if err != nil {
		return nil, err
	}
	m.add(cleanup) // the move happens even when it failed
	r.state.complete(here, false)
	if here+1 == len(r.Chapters) {
		m.OK, m.Message = true, "track complete"
		return m, r.save()
	}
	r.state.Current, r.state.Entered = here+1, nil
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
	for i := from; i < target; i++ {
		entered := i == from && r.state.entered()
		r.state.Current = i
		for _, kind := range []track.Kind{track.Setup, track.Solve, track.Cleanup} {
			if kind == track.Setup && entered {
				continue
			}
			s, err := r.script(i, kind)
			if err != nil {
				return nil, err
			}
			if !m.add(s).OK() && kind != track.Cleanup {
				r.state.Entered = nil
				return m.stop(fmt.Sprintf("%s failed in %s", kind, r.Chapters[i].Dir)), r.save()
			}
		}
		r.state.complete(i, true)
	}
	r.state.Current, r.state.Entered = target, nil
	return r.enter(m)
}
