package server

import (
	"net/http"
	"net/url"
	"path/filepath"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/files"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/terminal"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/track"
)

// The terminal tabs that root gives out: a shell of its own, or the tab's
// command. The others are the student's service, see cfg.TerminalURL.
const terminalPath = "/api/terminal"

// The same for the files of the editor tabs. The others: cfg.FilesURL.
const filesPath = "/api/files"

// givesRoot reports whether a terminal or editor tab on this machine comes from root.
func (p *player) givesRoot(hostname string) bool {
	return p.cfg.RootTabs && (p.cfg.Local(hostname) || p.cfg.Machines[hostname].Scripts != "")
}

func rootURL(t track.Tab) string {
	q := url.Values{}
	for key, value := range map[string]string{"machine": t.Hostname, "cmd": t.Cmd} {
		if value != "" {
			q.Set(key, value)
		}
	}
	if len(q) == 0 {
		return terminalPath
	}
	return terminalPath + "?" + q.Encode()
}

// terminal serves a terminal tab. Only what a tab of this lab asks for: where
// all of them are a student's, the page's address is no way to root.
func (s *server) terminal(w http.ResponseWriter, r *http.Request) {
	name, cmd := r.URL.Query().Get("machine"), r.URL.Query().Get("cmd")
	if !s.givesRoot(name) || !s.hasTerminal(name, cmd) {
		fail(w, http.StatusNotFound, "no such terminal")
		return
	}
	s.rootShell(w, r, name, cmd)
}

func (s *server) hasTerminal(name, cmd string) bool {
	// One past the last chapter: the tabs of the lab itself.
	for chapter := range len(s.runner.Chapters) + 1 {
		for _, t := range s.labTabs(chapter) {
			if t.Type == "terminal" && t.Hostname == name && t.Cmd == cmd {
				return true
			}
		}
	}
	return false
}

func editorPath(t track.Tab) string {
	if t.Path == "" {
		return "/"
	}
	return t.Path
}

// editorFolder is the folder of an editor tab, also only what a tab asks for.
func (s *server) editorFolder(name, root string) (files.Folder, error) {
	for chapter := range len(s.runner.Chapters) + 1 {
		for _, t := range s.labTabs(chapter) {
			if t.Type == "code" && t.Hostname == name && editorPath(t) == root && s.givesRoot(name) {
				return files.NewFolder(s.rootAddress(name), root)
			}
		}
	}
	return files.Folder{}, &files.Error{Status: http.StatusNotFound, Message: "no such folder"}
}

// rootAddress is where root's key opens the machine, "" for this host.
func (s *server) rootAddress(name string) string {
	if s.cfg.Local(name) {
		return ""
	}
	return s.cfg.Machines[name].Scripts
}

// rootShell serves a shell with the rights that the scripts have: root's here,
// and those of root's key on the other machines.
func (s *server) rootShell(w http.ResponseWriter, r *http.Request, name, cmd string) {
	root := &terminal.Root{Cmd: cmd}
	if s.cfg.Kubeconfig != "" {
		root.Env = []string{"KUBECONFIG=" + s.cfg.Kubeconfig}
	}
	terminal.Serve(w, r, terminal.Shell{
		SSH: "ssh", Dir: filepath.Join(s.cfg.StateDir, "shell"), Address: s.rootAddress(name), Home: s.cfg.Home, Root: root,
	})
}
