package runner

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/config"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/track"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/vars"
)

// The test program stands in for the player when a script calls `agent`.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == "agent" {
		os.Exit(vars.Agent(os.Getenv(vars.EnvFile), os.Getenv(vars.EnvMachine), os.Args[2:], os.Stdout, os.Stderr))
	}
	os.Exit(m.Run())
}

// Which scripts each chapter of the test track has.
var scripts = []string{"setup check solve", "setup check solve cleanup", "check solve", "setup solve check", ""}

type lab struct {
	*Runner
	t     *testing.T
	dir   string
	built bool // the installer built the lab: no track_scripts
}

// newLab makes a track whose scripts note that they ran. body adds lines to
// some, by "<chapter> <kind>".
func newLab(t *testing.T, body map[string]string) *lab {
	t.Helper()
	l := &lab{t: t, dir: t.TempDir()}
	for i, kinds := range scripts {
		chapter := fmt.Sprintf("%s/track/%02d-c%d", l.dir, i+1, i+1)
		write(t, chapter+"/assignment.md", fmt.Sprintf("---\ntitle: C%d\n---\nip [[ Instruqt-Var key=\"IP\" hostname=\"kvm-host\" ]]", i+1))
		for _, kind := range strings.Fields(kinds) {
			name := fmt.Sprintf("%d %s", i+1, kind)
			write(t, chapter+"/"+kind+"-kvm-host", fmt.Sprintf("#!/bin/bash\necho '%s' >> \"$HOME/calls\"\necho '%s output'\n%s\n", name, name, body[name]))
		}
	}
	if err := os.Mkdir(l.dir+"/home", 0o755); err != nil {
		t.Fatal(err)
	}
	l.restart()
	return l
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
}

func (l *lab) restart() {
	l.t.Helper()
	r, err := New(&config.Config{
		TrackDir: l.dir + "/track", StateDir: l.dir + "/state", Host: "kvm-host", Home: l.dir + "/home", Kubeconfig: "/kc", CheckTimeout: 60, SandboxID: "box", Track: true,
		TrackScripts: !l.built,
	}, l.dir+"/state")
	if err != nil {
		l.t.Fatal(err)
	}
	l.Runner = r
}

// whole gives the track scripts of its own, which note that they ran.
func (l *lab) whole(setup string) {
	l.t.Helper()
	write(l.t, l.dir+"/track/track_scripts/setup-kvm-host", "echo 'track setup' >> \"$HOME/calls\"\n"+setup)
	write(l.t, l.dir+"/track/track_scripts/cleanup-kvm-host", "echo \"track cleanup $(agent variable get ID)\" >> \"$HOME/calls\"")
	l.restart()
}

// calls gives the scripts that ran since the last time it was asked.
func (l *lab) calls() []string {
	raw, _ := os.ReadFile(l.dir + "/home/calls")
	_ = os.Remove(l.dir + "/home/calls")
	return strings.Split(strings.TrimSpace(string(raw)), "\n")
}

func (l *lab) wantCalls(want ...string) {
	l.t.Helper()
	if got := l.calls(); !slices.Equal(got, want) {
		l.t.Errorf("ran %q, want %q", got, want)
	}
}

func (l *lab) at(current int, entered bool, completed, skipped []int) {
	l.t.Helper()
	got := l.Position()
	if got.Current != current || got.Entered != entered || !slices.Equal(got.Completed, completed) || !slices.Equal(got.Skipped, skipped) {
		l.t.Errorf("position %+v", got)
	}
}

func (l *lab) must(m *Move, err error) *Move {
	l.t.Helper()
	if err != nil {
		l.t.Fatal(err)
	}
	return m
}

func (l *lab) passes(m *Move, err error) {
	l.t.Helper()
	if m := l.must(m, err); !m.OK {
		l.t.Fatalf("%+v", m)
	}
}

func (l *lab) fails(message string, move func() (*Move, error)) *Move {
	l.t.Helper()
	m := l.must(move())
	if m.OK || m.Message != message {
		l.t.Fatalf("%+v", m)
	}
	return m
}

func (l *lab) refuses(_ *Move, err error) {
	l.t.Helper()
	var refused RefusedError
	if !errors.As(err, &refused) {
		l.t.Errorf("not refused: %v", err)
	}
}

func TestTheWayThrough(t *testing.T) {
	l := newLab(t, map[string]string{"2 cleanup": "exit 1"})
	l.refuses(l.Check())
	l.passes(l.Enter())
	l.refuses(l.Next())
	l.passes(l.Check())
	l.wantCalls("1 setup", "1 check", "2 setup")
	l.at(1, true, []int{0}, nil)

	m := l.must(l.Check())
	l.wantCalls("2 check", "2 cleanup")
	if !m.OK || len(m.Scripts) != 2 || m.Scripts[1].Exit != 1 {
		t.Errorf("a failing cleanup is recorded and the move still happens: %+v", m)
	}
	l.at(2, true, []int{0, 1}, nil) // chapter 3 has no setup
	l.passes(l.Check())
	l.passes(l.Check())
	l.refuses(l.Check())
	if m := l.must(l.Next()); !m.OK || m.Message != "track complete" {
		t.Errorf("%+v", m)
	}
	l.restart()
	l.at(4, true, []int{0, 1, 2, 3, 4}, nil)
}

func TestAFailingCheckStays(t *testing.T) {
	l := newLab(t, map[string]string{"1 check": "exit 3"})
	l.passes(l.Enter())
	m := l.fails("check failed", l.Check)
	if m.Scripts[0].Exit != 3 || m.Scripts[0].Output != "1 check output\n" {
		t.Errorf("%+v", m.Scripts[0])
	}
	l.at(0, true, nil, nil)
}

func TestAFailedSetupBlocksCheckUntilARetryPasses(t *testing.T) {
	l := newLab(t, map[string]string{"1 setup": `[ -e "$HOME/fixed" ]`})
	l.fails("setup failed; retry before checking", l.Enter)
	l.refuses(l.Check())
	write(t, l.dir+"/home/fixed", "")
	l.passes(l.Enter())
	l.passes(l.Check())
}

func TestSkip(t *testing.T) {
	l := newLab(t, nil)
	l.passes(l.Enter())
	l.passes(l.Check())
	l.calls()
	l.passes(l.Skip(3))
	l.wantCalls("2 solve", "2 cleanup", "3 solve", "4 setup") // 2 was entered already
	l.at(3, true, []int{0, 1, 2}, []int{1, 2})
	for _, target := range []int{-1, 1, 3, 5} {
		l.refuses(l.Skip(target))
	}
}

func TestSkipStopsWhereItFails(t *testing.T) {
	for script, ran := range map[string][]string{
		"2 setup": {"1 solve", "2 setup"},
		"2 solve": {"1 solve", "2 setup", "2 solve"},
	} {
		l := newLab(t, map[string]string{script: "exit 1"})
		l.passes(l.Enter())
		l.calls()
		l.fails(strings.Fields(script)[1]+" failed in 02-c2", func() (*Move, error) { return l.Skip(3) })
		l.wantCalls(ran...)
		l.at(1, script == "2 solve", []int{0}, []int{0}) // a setup that passed counts
	}
}

func TestStateFromBefore(t *testing.T) {
	l := newLab(t, nil)
	// As the Python version wrote it, before it knew of skipped chapters.
	write(t, l.dir+"/state/state.json", `{"chapters": ["01-c1", "02-c2", "03-c3", "04-c4", "05-c5"], "current": 2, "entered": 2, "completed": [0, 1]}`)
	l.restart()
	l.at(2, true, []int{0, 1}, nil)
	// Another track starts afresh.
	if err := os.RemoveAll(l.dir + "/track/05-c5"); err != nil {
		t.Fatal(err)
	}
	l.restart()
	l.at(0, false, nil, nil)
}

func TestWhatAScriptGets(t *testing.T) {
	t.Setenv("AWS_SECRET_ACCESS_KEY", "leak")
	l := newLab(t, map[string]string{"1 setup": `agent variable set IP 192.0.2.10; env > "$HOME/env"; pwd > "$HOME/pwd"`})
	l.passes(l.Enter())
	raw, _ := os.ReadFile(l.dir + "/home/env")
	env := map[string]string{}
	for line := range strings.Lines(string(raw)) {
		k, v, _ := strings.Cut(strings.TrimSpace(line), "=")
		env[k] = v
	}
	want := map[string]string{
		"PATH": l.dir + "/state/bin:" + systemPath, "HOME": l.dir + "/home", "KUBECONFIG": "/kc", "LANG": "C.UTF-8",
		vars.EnvFile: l.dir + "/state/vars.json", vars.EnvMachine: "kvm-host", "_SANDBOX_ID": "box", "RODEO_PLAYER_FAILED": l.dir + "/state/failed",
	}
	for _, own := range []string{"PWD", "OLDPWD", "SHLVL", "_", "BASH_FUNC_fail-message%%", "exit 1", "}"} { // bash's, and a function in it
		delete(env, own)
	}
	if !maps.Equal(env, want) {
		t.Errorf("environment %v", env)
	}
	if pwd, _ := os.ReadFile(l.dir + "/home/pwd"); string(pwd) != l.dir+"/track/01-c1\n" {
		t.Errorf("runs in %s", pwd)
	}
	if text, err := l.Render(&l.Chapters[0]); err != nil || !strings.Contains(text, "192.0.2.10") {
		t.Error(text, err)
	}
	if v, err := l.Variables(); err != nil || v["_SANDBOX_ID"] != "box" {
		t.Error(v, err)
	}
}

func TestHistoryHasNoOutput(t *testing.T) {
	l := newLab(t, map[string]string{"1 setup": "echo SECRET"})
	l.passes(l.Enter())
	raw, err := os.ReadFile(l.dir + "/state/history.jsonl")
	if err != nil || strings.Contains(string(raw), "SECRET") || !strings.Contains(string(raw), `"kind":"setup"`) {
		t.Error(string(raw), err)
	}
}

func TestRun(t *testing.T) {
	alive := filepath.Join(t.TempDir(), "alive")
	for name, c := range map[string]struct {
		script  string
		timeout time.Duration
		max     int
		want    result
	}{
		"both outputs":  {"echo a; echo b >&2; exit 4", time.Minute, 100, result{code: 4, output: "a\nb\n"}},
		"a signal":      {"kill -TERM $$", time.Minute, 100, result{code: -15}},
		"timeout":       {"echo a; (sleep 2; touch " + alive + ") & sleep 30", time.Second, 100, result{code: -9, output: "a\n", timedOut: true}},
		"output closed": {"exec >&- 2>&-; sleep 30", time.Second, 100, result{code: -9, timedOut: true}},
		"left group":    {"setsid sleep 6 & sleep .2; echo a", time.Second, 100, result{output: "a\n", timedOut: true}},
		"long":          {"printf %050d 0; echo; echo end", time.Minute, 5, result{output: "[... 50 bytes truncated ...]\n\nend\n"}},
		"not text":      {`printf '\377a'`, time.Minute, 100, result{output: "\uFFFDa"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			got, err := run([]string{"/bin/bash", "-c", c.script}, "/", nil, c.timeout, &tail{max: c.max})
			if err != nil || got.took > 5*time.Second {
				t.Error(got.took, err)
			}
			if got.took = 0; got != c.want {
				t.Errorf("%+v", got)
			}
		})
	}
	t.Cleanup(func() {
		time.Sleep(1500 * time.Millisecond) // it would have been there by now
		if _, err := os.Stat(alive); err == nil {
			t.Error("a background process outlived the timeout")
		}
	})
}

func TestTrackTest(t *testing.T) {
	l := newLab(t, map[string]string{"3 check": "exit 1"})
	var got []string
	report := func(c *ChapterTest) { got = append(got, fmt.Sprint(c.Chapter, " ", c.FirstCheckOK(), " ", c.OK())) }
	ok, err := l.Test(map[string]string{"01-c1": "fail", "02-c2": "pass", "03-c3": "fail"}, true, report)
	if want := []string{"01-c1 false false", "02-c2 true true", "03-c3 true false", "04-c4 true true", "05-c5 true true"}; ok || err != nil || !reflect.DeepEqual(got, want) {
		t.Error(ok, err, got)
	}
	if calls := l.calls(); !slices.Equal(calls[:9], []string{"1 setup", "1 check", "1 solve", "1 check", "2 setup", "2 check", "2 solve", "2 check", "2 cleanup"}) {
		t.Error(calls)
	}
	got = nil
	if _, err := l.Test(nil, false, report); err != nil || len(got) != 3 {
		t.Error("goes on after a failure", got, err)
	}
}

func TestTheTracksOwnScripts(t *testing.T) {
	l := newLab(t, nil)
	l.whole(`agent variable set ID 7; [ -e "$HOME/ok" ]`)
	l.fails("the lab's setup failed; retry it first", l.Enter)
	l.fails("the lab's setup failed; retry it first", func() (*Move, error) { return l.Skip(1) })
	l.at(0, false, nil, nil)
	l.wantCalls("track setup", "track setup")
	write(t, l.dir+"/home/ok", "")
	l.passes(l.Enter())
	l.wantCalls("track setup", "1 setup")
	// Once is enough, also after a restart.
	l.restart()
	l.passes(l.Enter())
	l.passes(l.Skip(1))
	l.wantCalls("1 solve", "2 setup")
	if run, err := l.Cleanup(); err != nil || !run.OK() || len(run) != 1 {
		t.Error(run, err)
	}
	l.wantCalls("track cleanup 7")
}

func TestATrackWhoseLabIsAlreadyBuilt(t *testing.T) {
	l := newLab(t, nil)
	l.built = true
	l.whole("exit 1")
	write(t, l.dir+"/track/track_scripts/setup-unknown", "")
	l.restart()
	l.passes(l.Enter())
	if run, err := l.Cleanup(); err != nil || run != nil {
		t.Error(run, err)
	}
	l.wantCalls("1 setup")
	l.built = false
	if _, err := New(&config.Config{TrackDir: l.dir + "/track", Host: "kvm-host", Track: true, TrackScripts: true}, l.dir+"/state"); err == nil || !strings.Contains(err.Error(), "unknown") {
		t.Error("a track script for a machine nobody knows:", err)
	}
}

func TestTrackTestOfTheWhole(t *testing.T) {
	l := newLab(t, nil)
	l.whole("agent variable set ID 7")
	test := func() (chapters []string, calls []string) {
		t.Helper()
		r, err := ForTest(l.cfg, l.dir+"/test-state")
		if err != nil {
			t.Fatal(err)
		}
		if ok, err := r.Test(nil, false, func(c *ChapterTest) { chapters = append(chapters, c.Chapter) }); !ok || err != nil {
			t.Fatal(ok, err)
		}
		return chapters, l.calls()
	}
	chapters, calls := test()
	if len(chapters) != 6 || chapters[5] != track.ScriptsDir || calls[0] != "track setup" || calls[len(calls)-1] != "track cleanup 7" {
		t.Error(chapters, calls)
	}
	// Not under the student, whose lab it would undo.
	l.passes(l.Enter())
	l.calls()
	if chapters, calls = test(); len(chapters) != 5 || slices.Contains(calls, "track setup") || slices.ContainsFunc(calls, func(c string) bool { return strings.HasPrefix(c, "track cleanup") }) {
		t.Error(chapters, calls)
	}
}

func TestEveryStartHasItsOwnName(t *testing.T) {
	path := t.TempDir() + "/state.json"
	read := func(chapters ...string) string {
		s, err := loadState(path, chapters)
		if err != nil || s.Lab == "" {
			t.Fatal(s, err)
		}
		if err := s.save(path); err != nil {
			t.Fatal(err)
		}
		return s.Lab
	}
	first := read("01-a")
	if read("01-a") != first {
		t.Error("a restart looks like another lab")
	}
	other := read("01-b")
	if other == first {
		t.Error("another track looks like the same lab")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if read("01-b") == other {
		t.Error("a reset looks like the same lab")
	}
}
