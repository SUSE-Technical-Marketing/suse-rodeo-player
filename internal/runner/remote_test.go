package runner

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/config"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/track"
)

// An ssh that stays on this computer. Each machine has a home of its own; one
// that has none is down.
const fakeSSH = `#!/bin/bash
while [ "$1" != -T ]; do shift; done
shift 5
cd "$(dirname "$0")/$1" 2>/dev/null || { echo "ssh: connect to host $1: No route to host" >&2; exit 255; }
HOME=$PWD sh -c "$2" # no exec: killing ssh does not kill what runs there
`

// newCluster has one chapter with these scripts, by file name.
func newCluster(t *testing.T, scripts map[string]string) *lab {
	t.Helper()
	l := &lab{t: t, dir: t.TempDir()}
	write(t, l.dir+"/track/01-one/assignment.md", "one")
	for name, text := range scripts {
		write(t, l.dir+"/track/01-one/"+name, text)
	}
	write(t, l.dir+"/net/ssh", fakeSSH)
	for _, home := range []string{"home", "net/vega", "net/polaris"} {
		if err := os.MkdirAll(l.dir+"/"+home, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	r, err := New(&config.Config{
		TrackDir: l.dir + "/track", Host: "kvm-host", Home: l.dir + "/home", CheckTimeout: 60, Track: true,
		Machines: map[string]config.Machine{
			"vega":    {Scripts: "vega", Environment: config.Environment{Variables: map[string]string{"RANCHER_HOSTNAME": "it's $polaris"}}},
			"polaris": {Scripts: "polaris"}, "down": {Scripts: "down"},
		},
	}, l.dir+"/state")
	if err != nil {
		t.Fatal(err)
	}
	r.ssh = l.dir + "/net/ssh"
	l.Runner = r
	return l
}

func (l *lab) run(kind track.Kind) Run {
	l.t.Helper()
	run, err := l.scripts(0, kind)
	if err != nil {
		l.t.Fatal(err)
	}
	return run
}

func TestAScriptOnAnotherMachine(t *testing.T) {
	l := newCluster(t, map[string]string{"check-vega": `#!/bin/bash
echo "$PWD|$RANCHER_HOSTNAME|$LANG|$(cat; echo no input)"
agent variable set A "two
lines & 'é'"
agent variable set EMPTY ""
[ "$(agent variable get A)" = "two
lines & 'é'" ] && [ -z "$(agent variable get EMPTY)" ] && echo same
agent variable get NONE; echo "code $?"
agent nonsense; echo "code $?"
echo "$0"
exit 7
`})
	s := l.run(track.Check)[0]
	out := strings.Split(s.Output, "\n")
	want := []string{l.dir + "/net/vega|it's $polaris|C.UTF-8|no input", "same", "code 1", `agent: unsupported command "nonsense"`}
	if s.Exit != 7 || s.Machine != "vega" || !slices.Equal(out[:4], want) || out[len(out)-3] != "code 2" {
		t.Errorf("%+v", s)
	}
	if v, _ := l.Variables(); v["vega/A"] != "two\nlines & 'é'" {
		t.Errorf("%q", v)
	}
	if _, err := os.Stat(filepath.Dir(out[len(out)-2])); !os.IsNotExist(err) {
		t.Error("left on the machine:", out, err)
	}
}

func TestMachinesTakeTurns(t *testing.T) {
	const step = "sleep .1; cat %[1]s/turns; echo $_NAME >> %[1]s/turns; [ ! -e %[1]s/fail-$_NAME ]"
	scripts := map[string]string{}
	l := newCluster(t, nil)
	for _, kind := range []string{"setup", "check", "solve", "cleanup"} {
		// Not in the order that the names are in the configuration or start running in.
		for _, name := range []string{"vega", "kvm-host", "polaris"} {
			scripts[kind+"-"+name] = "_NAME=" + name + "; " + fmt.Sprintf(step, l.dir)
		}
	}
	dir := l.dir
	l = newCluster(t, scripts)
	for _, kind := range []track.Kind{track.Setup, track.Check, track.Solve, track.Cleanup} {
		write(t, dir+"/turns", "")
		run := l.run(kind)
		if !run.OK() || len(run) != 3 || run[2].Machine != "vega" || run[2].Output != "kvm-host\npolaris\n" {
			t.Errorf("%s: %+v", kind, run)
		}
	}
	// The rest does not run after one that failed, except to clean up.
	write(t, dir+"/fail-polaris", "")
	for kind, want := range map[track.Kind]int{track.Setup: 2, track.Check: 2, track.Solve: 2, track.Cleanup: 3} {
		if run := l.run(kind); len(run) != want || run.OK() || run.Failed().Machine != "polaris" {
			t.Errorf("%s: %d ran", kind, len(run))
		}
	}
}

// Real setups log in for the first time or pick a password: once is all they can.
func TestASetupThatPassedNeverRunsAgain(t *testing.T) {
	l := newCluster(t, map[string]string{"solve-kvm-host": "exit 1"})
	for _, folder := range []string{"track_scripts", "01-one"} {
		for _, name := range []string{"kvm-host", "polaris", "vega"} {
			write(t, l.dir+"/track/"+folder+"/setup-"+name, fmt.Sprintf("echo '%s %s' >> %s/home/calls; [ ! -e %[3]s/fail-%[1]s-%[2]s ]", folder, name, l.dir))
		}
		write(t, l.dir+"/fail-"+folder+"-polaris", "")
	}
	write(t, l.dir+"/track/02-two/assignment.md", "two")
	l.cfg.TrackScripts = true
	restart := func() {
		r, err := New(l.cfg, l.dir+"/state")
		if err != nil {
			t.Fatal(err)
		}
		r.ssh = l.ssh
		l.Runner = r
	}
	restart()
	if !l.Untouched() {
		t.Error("nothing ran yet")
	}
	l.fails("the lab's setup failed; retry it first", l.Prepare)
	l.wantCalls("track_scripts kvm-host", "track_scripts polaris")
	restart()
	want := []MachineSetup{{"kvm-host", false, true, false}, {"polaris", false, false, true}, {"vega", false, false, false}}
	if p := l.Position(); l.Untouched() || p.Prepared || !slices.Equal(p.Machines, want) {
		t.Errorf("%+v", p)
	}
	l.fails("the lab's setup failed; retry it first", l.Enter)
	l.wantCalls("track_scripts polaris")
	_ = os.Remove(l.dir + "/fail-track_scripts-polaris")
	l.fails("setup failed; retry before checking", l.Enter)
	l.wantCalls("track_scripts polaris", "track_scripts vega", "01-one kvm-host", "01-one polaris")
	if p := l.Position(); !p.Prepared || !p.Stuck || p.Entered {
		t.Errorf("%+v", p)
	}
	_ = os.Remove(l.dir + "/fail-01-one-polaris")
	restart()
	l.fails("solve failed in 01-one", func() (*Move, error) { return l.Skip(1) })
	l.wantCalls("01-one polaris", "01-one vega")
	l.at(0, true, nil, nil)
	l.passes(l.Enter())
	l.fails("solve failed in 01-one", func() (*Move, error) { return l.Skip(1) })
	if calls := l.calls(); calls[0] != "" {
		t.Error("ran again:", calls)
	}
}

// The service was stopped while a setup ran: nobody knows how far that got.
func TestASetupThatWasCutOff(t *testing.T) {
	l := newLab(t, nil)
	l.whole("")
	l.state.setUp(track.ScriptsDir, "kvm-host", started)
	if err := l.Keep(); err != nil {
		t.Fatal(err)
	}
	l.restart()
	if p := l.Position(); l.Untouched() || p.Prepared || !p.Machines[0].Started {
		t.Errorf("%+v", p)
	}
	l.passes(l.Prepare())
	l.wantCalls("track setup")
	if p := l.Position(); !p.Prepared || !p.Machines[0].Done {
		t.Errorf("%+v", p)
	}
}

func TestLogs(t *testing.T) {
	l := newCluster(t, map[string]string{
		"setup-kvm-host": "echo one; [ -e $HOME/ok ]", "setup-vega": "echo two; until [ -e go ]; do sleep .02; done; echo three",
	})
	l.fails("setup failed; retry before checking", l.Enter)
	logs := l.Logs()
	if s, err := logs[0].End(); len(logs) != 1 || s.Exit != 1 || err != nil || logs[0].Text() != "one\n" {
		t.Errorf("%+v %v", s, err)
	}
	write(t, l.dir+"/home/ok", "")
	done := make(chan struct{})
	go func() { defer close(done); _, _ = l.Enter() }()
	until := func(want string) *Log {
		t.Helper()
		for range 500 {
			if logs := l.Logs(); len(logs) == 2 && logs[1].Text() == want {
				return logs[1]
			}
			time.Sleep(10 * time.Millisecond)
		}
		t.Fatal("no such log")
		return nil
	}
	if s, err := until("two\n").End(); s != nil || err != nil {
		t.Error("it still runs", s, err)
	}
	write(t, l.dir+"/net/vega/go", "")
	<-done
	if s, _ := until("two\nthree\n").End(); !s.OK() || s.Machine != "vega" {
		t.Errorf("%+v", s)
	}
}

func TestManyQuestionsAtOnce(t *testing.T) {
	l := newCluster(t, map[string]string{"setup-vega": `for i in $(seq 30); do { agent variable set V$i $i; [ "$(agent variable get V$i)" = $i ] || echo wrong $i; } & done; wait`})
	if run := l.run(track.Setup); !run.OK() || run[0].Output != "" {
		t.Errorf("%+v", run[0])
	}
	if v, _ := l.Variables(); len(v) != 30 {
		t.Error(len(v))
	}
}

func TestAllChecksMustPass(t *testing.T) {
	l := newCluster(t, map[string]string{"check-kvm-host": "exit 0", "check-vega": `[ -e ok ] || fail-message "make ok"`})
	l.passes(l.Enter())
	m := l.fails("check failed", l.Check)
	if s := m.Scripts.Failed(); s.Machine != "vega" || s.Exit != 1 || s.Output != "FAIL: make ok\n" {
		t.Errorf("%+v", s)
	}
	write(t, l.dir+"/net/vega/ok", "")
	l.passes(l.Check())
}

func TestFailMessageEndsTheScript(t *testing.T) {
	for script, want := range map[string]string{
		`[ -e ok ] || fail-message "not  yet"; echo end`:                            "FAIL: not  yet\n",
		"#!/bin/bash\nif true; then fail-message one; fi\nfail-message two; exit 0": "FAIL: one\n",
		// These end only a part of the script, and it has failed all the same.
		`(fail-message one); echo end`:                                     "FAIL: one\nend\n",
		"#!/usr/bin/env python3\nimport os; os.system('fail-message one')": "FAIL: one\n",
	} {
		l := newCluster(t, map[string]string{"check-kvm-host": "cd; " + script, "check-vega": script})
		if strings.HasPrefix(script, "#!") {
			write(t, l.dir+"/track/01-one/check-kvm-host", script)
		}
		for _, s := range l.chapter(0).Scripts[track.Check] {
			res, err := l.script(s, l.dir, time.Minute, &tail{max: maxOutput})
			if err != nil || res.code != 1 || res.output != want {
				t.Errorf("%s on %s: %+v %v", script, s.Machine, res, err)
			}
		}
	}
}

func TestAMachineThatIsAway(t *testing.T) {
	l := newCluster(t, map[string]string{"check-down": "exit 0"})
	s := l.run(track.Check)[0]
	if s.OK() || s.Exit != 255 || !strings.Contains(s.Output, "No route") || !strings.Contains(s.Output, "the connection to this machine failed") {
		t.Errorf("%+v", s)
	}
}

func TestATimeoutStopsTheScriptThereToo(t *testing.T) {
	l := newCluster(t, map[string]string{"check-vega": "echo $$ > pid; echo busy; sleep 60 & wait"})
	l.checkTimeout = time.Second
	s := l.run(track.Check)[0]
	if !s.TimedOut || s.OK() || !strings.HasPrefix(s.Output, "busy\n") || s.Took > 5*time.Second {
		t.Errorf("%+v", s)
	}
	l.gone("net/vega/pid")
}

// gone waits until the script whose process number is in the file has ended.
func (l *lab) gone(file string) {
	l.t.Helper()
	raw, _ := os.ReadFile(l.dir + "/" + file)
	pid, err := strconv.Atoi(strings.TrimSpace(string(raw)))
	if err != nil {
		l.t.Fatal(err)
	}
	for range 100 {
		if syscall.Kill(-pid, 0) != nil {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	l.t.Error("it still runs")
}

func TestWhatAScriptLeavesRunning(t *testing.T) {
	l := newCluster(t, map[string]string{"setup-vega": "sleep 20 & echo started"})
	if s := l.run(track.Setup)[0]; !s.OK() || s.Output != "started\n" || s.Took > 5*time.Second {
		t.Errorf("%+v", s)
	}
}

func TestUnknownMachines(t *testing.T) {
	for name, text := range map[string]string{
		"check-vega.sh": "", "check-orion": "", "assignment.md": "---\ntabs: [{title: T, type: terminal, hostname: orion}]\n---\n",
	} {
		dir := t.TempDir()
		write(t, dir+"/track/01-one/assignment.md", "one")
		write(t, dir+"/track/01-one/"+name, text)
		c := &config.Config{TrackDir: dir + "/track", Host: "kvm-host", Track: true, Machines: map[string]config.Machine{"vega": {Scripts: "vega"}}}
		if _, err := New(c, dir+"/state"); err == nil || !strings.Contains(err.Error(), "only kvm-host, vega") {
			t.Error(name, err)
		}
	}
}

func TestAShutdownStopsTheScript(t *testing.T) {
	// Its parent is the shell of remote.sh, which gets the signal.
	l := newCluster(t, map[string]string{"setup-vega": "echo $$ > pid; kill $PPID; sleep 30"})
	if s := l.run(track.Setup)[0]; s.OK() || s.Took > 5*time.Second {
		t.Errorf("%+v", s)
	}
	l.gone("net/vega/pid")
}

func TestEachMachineHasItsVariables(t *testing.T) {
	const own = "agent variable set NAME %; agent variable set ONLY_% 1; agent variable get NAME"
	l := newCluster(t, map[string]string{
		"setup-kvm-host": strings.ReplaceAll(own, "%", "host"),
		"setup-vega":     strings.ReplaceAll(own, "%", "vega"),
		"check-polaris":  "agent variable get NAME; echo $?; agent variable get LAB",
	})
	if err := l.SetVariables(map[string]string{"LAB": "all"}); err != nil {
		t.Fatal(err)
	}
	if run := l.run(track.Setup); run[0].Output != "host\n" || run[1].Output != "vega\n" {
		t.Errorf("%+v %+v", run[0], run[1])
	}
	if run := l.run(track.Check); run[0].Output != "1\nall\n" {
		t.Errorf("another machine's variable: %+v", run[0])
	}
	l.Chapters[0].Body = `[[ Instruqt-Var key="NAME" hostname="kvm-host" ]], [[ Instruqt-Var key="NAME" ]], [[ Instruqt-Var key="NAME" hostname="vega" ]], [[ Instruqt-Var key="ONLY_host" hostname="vega" ]], [[ Instruqt-Var key="LAB" hostname="vega" ]]`
	text, err := l.Render(&l.Chapters[0])
	if text = regexp.MustCompile("<[^>]*>").ReplaceAllString(text, ""); err != nil || text != "host, host, vega, ONLY_host not set, all" {
		t.Error(text, err)
	}
}

func TestTheTracksEnvironment(t *testing.T) {
	const show = `echo "$_SANDBOX_ID|$FILE|$BOTH|$SPACES|$HOME|$(type -P agent | grep -c "/bin/agent$")"
echo "here $HERE"
agent variable get FILE; echo "code $?" # that is for what a script set
agent variable get SET; [ "$(basename "$PATH")" = more ] && echo path; true`
	scripts := map[string]string{"setup-kvm-host": "agent variable set SET own\n" + show, "setup-vega": show, "setup-polaris": show}
	l := newCluster(t, scripts)
	// As such files are: some exported and some not, one value in another, and more on the path.
	const file = `export FILE=%s
BOTH=file; SPACES="a  b $FILE"
export HOME=/nowhere PATH="$PATH:/more" # the player's own wins on the lab host
echo noise; cat; d=/nowhere; set -- lost
`
	home := l.dir + "/home"
	write(t, l.dir+"/host env", fmt.Sprintf(file, "host"))
	write(t, l.dir+"/vega.env", strings.Replace(fmt.Sprintf(file, "vega"), "HOME=/nowhere", "", 1))
	l.cfg.SandboxID, l.cfg.EnvFile, l.cfg.Variables = "box", l.dir+"/host env", map[string]string{"BOTH": "it's $config"}
	vega := l.cfg.Machines["vega"]
	vega.Environment = config.Environment{EnvFile: l.dir + "/vega.env", Variables: map[string]string{"BOTH": "vega's", "HERE": "vega only"}}
	l.cfg.Machines["vega"] = vega
	again := func() map[string]string {
		t.Helper()
		r, err := New(l.cfg, l.dir+"/state")
		if err != nil {
			t.Fatal(err)
		}
		r.ssh, l.Runner = l.dir+"/net/ssh", r
		out := map[string]string{}
		for _, s := range l.run(track.Setup) {
			out[s.Machine] = fmt.Sprint(s.Exit, " ", s.Output)
		}
		return out
	}
	want := map[string]string{
		"kvm-host": "0 noise\nbox|host|it's $config|a  b host|" + home + "|1\nhere \ncode 1\nown\npath\n",
		"vega":     "0 noise\nbox|vega|vega's|a  b vega|" + l.dir + "/net/vega|1\nhere vega only\ncode 1\npath\n",
		// It has none of the others', and says so.
		"polaris": "0 box||||" + l.dir + "/net/polaris|1\nhere \ncode 1\n",
	}
	if got := again(); !maps.Equal(got, want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
	// It is read again for every script, and a script does not run without it.
	write(t, l.dir+"/host env", "FILE=new")
	if err := os.Remove(l.dir + "/vega.env"); err != nil {
		t.Fatal(err)
	}
	got := again()
	if !strings.Contains(got["kvm-host"], "box|new|") || got["vega"] != "1 [rodeo player] cannot read env_file "+l.dir+"/vega.env\n" {
		t.Errorf("%q", got)
	}
}
