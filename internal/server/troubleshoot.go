package server

import (
	"math"
	"net/http"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/runner"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/terminal"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/track"
)

// For who finds out why a script fails: a root shell on every machine, and what
// the scripts said. Both give away the lab's passwords, so there is nothing here
// unless the configuration asks for it.
const troubleshootPath = "/api/troubleshoot"

type (
	troubleshootView struct {
		Terminals []tabView `json:"terminals"`
		Logs      []logView `json:"logs"` // the last one first
	}
	logView struct {
		ID      string     `json:"id"`
		Chapter int        `json:"chapter"` // -1: the track's own
		Kind    track.Kind `json:"kind"`
		Machine string     `json:"machine"`
		Started float64    `json:"started"`
		Running bool       `json:"running"`
		OK      bool       `json:"ok"`
		Seconds float64    `json:"seconds"`
		Output  *string    `json:"output,omitempty"`
	}
)

func (s *server) troubleshoot(w http.ResponseWriter, r *http.Request, what string) {
	if !s.cfg.Troubleshoot {
		fail(w, http.StatusNotFound, "not found")
		return
	}
	switch id, isLog := strings.CutPrefix(what, "log/"); {
	case what == "":
		reply(w, http.StatusOK, s.troubleshooting())
	case what == "terminal":
		s.rootShell(w, r)
	case isLog:
		for _, l := range s.runner.Logs() {
			if v := viewOf(l); v.ID == id {
				text := l.Text()
				v.Output = &text
				reply(w, http.StatusOK, v)
				return
			}
		}
		fail(w, http.StatusNotFound, "no such log")
	default:
		fail(w, http.StatusNotFound, "not found")
	}
}

func (s *server) troubleshooting() troubleshootView {
	v := troubleshootView{Logs: []logView{}}
	names := []string{s.cfg.Host}
	for name, m := range s.cfg.Machines {
		if m.Scripts != "" {
			names = append(names, name)
		}
	}
	slices.Sort(names[1:])
	for i, name := range names {
		v.Terminals = append(v.Terminals, tabView{
			Index: i, Title: "root on " + name, Type: "terminal", URL: withQuery(troubleshootPath+"/terminal", "machine", name),
		})
	}
	for _, l := range slices.Backward(s.runner.Logs()) {
		v.Logs = append(v.Logs, viewOf(l))
	}
	return v
}

func viewOf(l *runner.Log) logView {
	v := logView{Chapter: l.Chapter, Kind: l.Kind, Machine: l.Machine, Started: float64(l.Started.UnixMilli()) / 1000}
	// Not its place in the list: that changes while a page looks at it.
	v.ID = strconv.Itoa(l.Chapter) + "-" + string(l.Kind) + "-" + l.Machine
	script, err := l.End()
	took := time.Since(l.Started)
	if script != nil {
		took, v.OK = script.Took, script.OK()
	}
	v.Running = script == nil && err == nil
	v.Seconds = math.Round(took.Seconds()*10) / 10
	return v
}

// rootShell is a shell as the scripts have it: root here, and with root's key on
// the other machines.
func (s *server) rootShell(w http.ResponseWriter, r *http.Request) {
	name, address := r.URL.Query().Get("machine"), ""
	if !s.cfg.Local(name) {
		if address = s.cfg.Machines[name].Scripts; address == "" {
			fail(w, http.StatusNotFound, "no such machine")
			return
		}
	}
	terminal.Serve(w, r, terminal.Shell{
		SSH: "ssh", Dir: filepath.Join(s.cfg.StateDir, "shell"), Address: address,
		Home: s.cfg.Home, Env: []string{"KUBECONFIG=" + s.cfg.Kubeconfig},
	})
}
