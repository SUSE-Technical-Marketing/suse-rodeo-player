package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"testing/fstest"
	"time"

	"github.com/coder/websocket"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/config"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/track"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/vars"
)

const (
	playerName = "lab.example"
	hvName     = "hv.lab.example"
	raName     = "rancher.lab.example"
	token      = "the-token"
)

type lab struct {
	*server
	t   *testing.T
	dir string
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

func ptr(n int) *int { return &n }

// newLab has three chapters: two with a check that wants the file ok-N, and one
// without. change edits the configuration, and the lab's folder, first.
func newLab(t *testing.T, change func(dir string, c *config.Config)) *lab {
	t.Helper()
	dir := t.TempDir()
	for n, name := range []string{"01-one", "02-two", "03-three"} {
		n++
		chapter := dir + "/track/" + name
		write(t, chapter+"/assignment.md", fmt.Sprintf(`---
title: "<span id="a.%d" lang="en">Chapter %d</span>"
tabs:
- {title: Harvester, type: service, port: 8443}
- {title: Terminal, type: terminal}
- {title: Files, type: code, hostname: kvm-host, path: ~/app}
---
Hello [[ Instruqt-Var key="PW" hostname="kvm-host" ]]
`, n, n))
		if n < 3 {
			write(t, chapter+"/setup-kvm-host", "#!/bin/bash\necho secret-password\n")
			write(t, chapter+"/check-kvm-host", fmt.Sprintf("#!/bin/bash\n[ -e \"$HOME/ok-%d\" ] || { echo \"FAIL: do chapter %d\"; exit 1; }\n", n, n))
			write(t, chapter+"/solve-kvm-host", fmt.Sprintf("#!/bin/bash\ntouch \"$HOME/ok-%d\"\n", n))
		}
	}
	c := &config.Config{
		TrackDir: dir + "/track", StateDir: dir + "/state", Home: dir, Host: "kvm-host", Track: true, CheckTimeout: 60, Title: "A <b> lab",
		TerminalURL: "/terminal/", FilesURL: "/files", TabURLs: map[string]string{"8443": "https://hv.lab.example/"},
	}
	if change != nil {
		change(dir, c)
	}
	page := fstest.MapFS{
		"index.html": {Data: []byte("<title>{{TITLE}}</title>")}, "index-1.js": {Data: []byte("js")}, "font.woff2": {Data: []byte("wOF2")},
		".hidden": {}, "sub/x.js": {},
	}
	s, err := newServer(c, page)
	if err != nil {
		t.Fatal(err)
	}
	return &lab{s, t, dir}
}

func withLogin(dir string, c *config.Config) {
	c.AuthFile = dir + "/auth.json"
	c.PublicName = playerName
	c.Sites = map[string]config.Site{"hv:443": {Host: hvName}, "rancher:443": {Host: raName}}
	if err := os.WriteFile(c.AuthFile, fmt.Appendf(nil, `{"secret": "%064x", "token": "%s"}`, 7, token), 0o600); err != nil {
		panic(err)
	}
}

type answer struct {
	*httptest.ResponseRecorder
	t *testing.T
}

func (a answer) json() (v map[string]any) {
	a.t.Helper()
	if err := json.Unmarshal(a.Body.Bytes(), &v); err != nil {
		a.t.Fatalf("%s: %v", a.Body, err)
	}
	return v
}

func (l *lab) do(method, target, body string, headers ...string) answer {
	r := httptest.NewRequest(method, target, strings.NewReader(body))
	for i := 0; i < len(headers); i += 2 {
		r.Header.Add(headers[i], headers[i+1])
	}
	w := httptest.NewRecorder()
	l.ServeHTTP(w, r)
	return answer{w, l.t}
}

func (l *lab) get(path string) answer { return l.do("GET", path, "") }

func (l *lab) post(path, body string) answer { return l.do("POST", path, body, "X-Rodeo-Player", "1") }

func (l *lab) wantStatus(want int, a answer) answer {
	l.t.Helper()
	if a.Code != want {
		l.t.Errorf("status %d, want %d: %.200s", a.Code, want, a.Body)
	}
	return a
}

// moves starts a move and returns the state after it.
func (l *lab) moves(action, body string) stateView {
	l.t.Helper()
	l.wantStatus(202, l.post("/api/"+action, body))
	for range 400 {
		if s := l.state(track.Original); s.Busy == nil {
			return s
		}
		time.Sleep(10 * time.Millisecond)
	}
	l.t.Fatal("still busy")
	return stateView{}
}

func TestPageAndItsFiles(t *testing.T) {
	l := newLab(t, nil)
	page := l.wantStatus(200, l.get("/"))
	if got := page.Body.String(); got != "<title>A &lt;b&gt; lab</title>" {
		t.Error(got)
	}
	if p := page.Header().Get("Content-Security-Policy"); !strings.Contains(p, "default-src 'self'") || strings.Contains(p, "script-src") {
		t.Error(p)
	}
	if a := l.wantStatus(200, l.get("/static/index-1.js")); a.Header().Get("Content-Type") != "text/javascript; charset=utf-8" || !strings.Contains(a.Header().Get("Cache-Control"), "max-age") {
		t.Error(a.Header())
	}
	for _, path := range []string{"/static/", "/static/.hidden", "/static/index.html", "/static/sub/x.js", "/static/../index-1.js", "/static/none.js", "/nothing", "/api/chapter/x", "/api/chapter/-1"} {
		l.wantStatus(404, l.get(path))
	}
	l.wantStatus(405, l.do("PUT", "/", ""))
	if _, err := New(l.cfg, fstest.MapFS{}); err == nil || !strings.Contains(err.Error(), "without the page") {
		t.Error(err)
	}
}

func TestTrackImagesAndNothingElse(t *testing.T) {
	l := newLab(t, func(dir string, _ *config.Config) {
		write(t, dir+"/track/assets/logos/suse.svg", "<svg/>")
		write(t, dir+"/track/assets/notes.txt", "")
		write(t, dir+"/track/outside.png", "")
		if err := os.Symlink("../outside.png", dir+"/track/assets/link.png"); err != nil {
			t.Fatal(err)
		}
	})
	a := l.wantStatus(200, l.get("/assets/logos/suse.svg"))
	if a.Header().Get("Content-Type") != "image/svg+xml" || !strings.Contains(a.Header().Get("Content-Security-Policy"), "sandbox") {
		t.Error(a.Header())
	}
	for _, path := range []string{"notes.txt", "..%2Foutside.png", "%2E%2E/outside.png", "link.png", "none.png", "logos", ""} {
		l.wantStatus(404, l.get("/assets/"+path))
	}
}

func TestStateBeforeAnything(t *testing.T) {
	s := newLab(t, nil).get("/api/state").json()
	for key, want := range map[string]any{
		"current": 0., "entered": false, "completed": []any{}, "skipped": []any{}, "readable": 0., "busy": nil, "busy_seconds": 0.,
		"busy_script": nil, "last": nil, "guide_url": "", "credentials": false, "title": "A <b> lab",
		"tabs": []any{
			map[string]any{"index": 0., "title": "Harvester", "type": "service", "url": "https://hv.lab.example/"},
			map[string]any{"index": 1., "title": "Terminal", "type": "terminal", "url": "/terminal/"},
			map[string]any{"index": 2., "title": "Files", "type": "code", "url": "/files?machine=&root=~%2Fapp"},
		},
	} {
		if got, ok := s[key]; !ok || !reflect.DeepEqual(got, want) {
			t.Errorf("%s = %v", key, got)
		}
	}
	first := s["chapters"].([]any)[0]
	if want := map[string]any{"index": 0., "title": "Chapter 1", "check": true, "number": nil, "name": "Chapter 1", "difficulty": ""}; !reflect.DeepEqual(first, want) {
		t.Error(first)
	}
}

func TestChapters(t *testing.T) {
	l := newLab(t, nil)
	if err := l.runner.SetVariables(map[string]string{"PW": "<pw&>"}); err != nil {
		t.Fatal(err)
	}
	c := l.wantStatus(200, l.get("/api/chapter/0")).json()
	if body := fmt.Sprint(c["body"]); !strings.Contains(body, "&lt;pw&amp;&gt;</code>") {
		t.Error(body)
	}
	if len(c["sections"].([]any)) != 1 || len(c["steps"].([]any)) != 1 || len(c["tabs"].([]any)) != 3 || c["teaser"] != "" {
		t.Error(c)
	}
	l.wantStatus(404, l.get("/api/chapter/1")) // no reading ahead
}

func TestMoves(t *testing.T) {
	l := newLab(t, nil)
	if s := l.moves("check", ""); s.Last.OK || !strings.Contains(s.Last.Message, "setup has not passed") {
		t.Errorf("%+v", s.Last)
	}
	s := l.moves("enter", "{}")
	if raw, _ := json.Marshal(s); !s.Entered || !s.Last.OK || strings.Contains(string(raw), "secret-password") || strings.Contains(string(raw), "output") {
		t.Errorf("%s", raw)
	}
	s = l.moves("check", `{"chapter": 0}`)
	if s.Current != 0 || s.Last.OK || *s.Last.Scripts[0].Output != "FAIL: do chapter 1\n" {
		t.Errorf("%+v", s.Last)
	}
	write(t, l.dir+"/ok-1", "")
	if s = l.moves("check", ""); s.Current != 1 || !s.Entered || !slices.Equal(s.Completed, []int{0}) {
		t.Errorf("%+v", s)
	}
	if s = l.moves("skip", `{"target": 2}`); s.Current != 2 || !slices.Equal(s.Skipped, []int{1}) {
		t.Errorf("%+v", s)
	}
	// A browser tab left behind on an older chapter cannot move the lab.
	if e := l.wantStatus(409, l.post("/api/next", `{"chapter": 1}`)).json(); e["error"] != "your lab is on chapter 3 now" {
		t.Error(e)
	}
	if s = l.moves("next", `{"chapter": 2}`); s.Last.Message != "track complete" {
		t.Errorf("%+v", s.Last)
	}
}

func TestMovesThatAreRefused(t *testing.T) {
	l := newLab(t, nil)
	l.wantStatus(403, l.do("POST", "/api/enter", ""))
	l.wantStatus(404, l.post("/api/back", `{"target": 0}`))
	for _, c := range [][2]string{{"skip", "{}"}, {"enter", "3"}, {"enter", `{"chapter": "x"}`}, {"enter", "{"}, {"enter", `{"x": "` + strings.Repeat("x", 2000) + `"}`}} {
		l.wantStatus(400, l.post("/api/"+c[0], c[1]))
	}
}

func TestOneMoveAtATime(t *testing.T) {
	l := newLab(t, func(dir string, _ *config.Config) {
		write(t, dir+"/track/02-two/setup-kvm-host", "#!/bin/bash\nuntil [ -e \"$HOME/go\" ]; do sleep .02; done\n")
		write(t, dir+"/ok-1", "")
	})
	l.moves("enter", "")
	l.wantStatus(202, l.post("/api/check", ""))
	l.wantStatus(409, l.post("/api/check", ""))
	// The check passed: the same move is on the next chapter's setup.
	for range 200 {
		if r := l.state(track.Original).BusyScript; r != nil && r.Kind == "setup" {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	time.Sleep(600 * time.Millisecond)
	s := l.state(track.Original)
	if *s.Busy != "check" || s.BusyScript.Chapter != 1 || s.BusyScript.Kind != "setup" || s.BusySeconds != 1 || s.Setup != working {
		t.Errorf("%+v %+v", s, s.BusyScript)
	}
	// The student is there already, and can read it meanwhile.
	if s.Current != 1 || s.Entered || !slices.Equal(s.Completed, []int{0}) {
		t.Errorf("%+v", s)
	}
	l.wantStatus(200, l.get("/api/chapter/1"))
	write(t, l.dir+"/go", "")
	l.settle()
	if s := l.state(track.Original); s.Current != 1 || s.Setup != done || s.BusySeconds != 0 || s.BusyScript != nil {
		t.Errorf("%+v", s)
	}
}

func TestTheTracksOwnSetupStartsByItself(t *testing.T) {
	setup := func(dir string, c *config.Config) {
		c.TrackScripts, c.StateDir = true, dir+"/state"
		write(t, dir+"/track/track_scripts/setup-kvm-host", "#!/bin/bash\necho ran >> \"$HOME/runs\"; until [ -e \"$HOME/go\" ]; do sleep .02; done; [ -e \"$HOME/good\" ]\n")
	}
	l := newLab(t, setup)
	see := func(prepared bool, how string) {
		t.Helper()
		if s := l.state(track.Original); s.Prepared != prepared || len(s.Machines) != 1 || s.Machines[0] != (machineSetup{"kvm-host", how}) || s.Setup != waiting {
			t.Errorf("%+v", s)
		}
	}
	runs := func(want int) {
		t.Helper()
		if raw, _ := os.ReadFile(l.dir + "/runs"); strings.Count(string(raw), "ran") != want {
			t.Errorf("ran %q, want %d", raw, want)
		}
	}
	see(false, waiting)
	l.begin()
	for range 200 {
		if l.state(track.Original).Machines[0].Setup == working {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	see(false, working)
	l.wantStatus(409, l.post("/api/enter", ""))
	write(t, l.dir+"/go", "")
	l.settle()
	see(false, failed)
	if s := l.state(track.Original); s.Last.Action != "prepare" || s.Last.OK || s.Last.Scripts[0].Exit != 1 {
		t.Errorf("%+v", s.Last)
	}
	// After a failure only someone who asks for it gets another try.
	l.begin()
	l.settle()
	runs(1)
	write(t, l.dir+"/good", "")
	l.moves("prepare", "")
	see(true, done)
	l.begin()
	l.settle()
	runs(2)
}

func TestTroubleshooting(t *testing.T) {
	l := newLab(t, nil)
	for _, path := range []string{"", "/", "/terminal?machine=kvm-host", "/log/0-setup-kvm-host"} {
		l.wantStatus(404, l.get("/api/troubleshoot"+path))
	}
	l = newLab(t, func(dir string, c *config.Config) {
		withLogin(dir, c)
		c.Troubleshoot = true
		c.Machines = map[string]config.Machine{"vega": {Scripts: "root@vega.lab"}, "looks-only": {Student: "sles@other.lab"}}
	})
	l.wantStatus(401, l.get("/api/troubleshoot"))
	cookie := l.do("GET", "/enter?t="+token, "", "X-Forwarded-Host", playerName).Header().Get("Set-Cookie")
	see := func(path string, status int) answer {
		t.Helper()
		return l.wantStatus(status, l.do("GET", "/api/troubleshoot"+path, "", "Cookie", cookie))
	}
	if got := see("", 200).json(); len(got["logs"].([]any)) != 0 || len(got["terminals"].([]any)) != 2 || strings.Contains(fmt.Sprint(got), "other") {
		t.Error(got)
	}
	l.wantStatus(202, l.do("POST", "/api/enter", "", "X-Rodeo-Player", "1", "Cookie", cookie))
	l.settle()
	first := see("", 200).json()["logs"].([]any)[0].(map[string]any)
	if first["id"] != "0-setup-kvm-host" || first["ok"] != true || first["running"] != false || first["output"] != nil {
		t.Error(first)
	}
	if got := see("/log/0-setup-kvm-host", 200).json(); got["output"] != "secret-password\n" {
		t.Error(got)
	}
	for _, path := range []string{"/log/1-setup-kvm-host", "/terminal?machine=looks-only", "/terminal?machine=root@elsewhere", "/x"} {
		see(path, 404)
	}
	l.shell("/api/troubleshoot/terminal?machine=kvm-host", cookie, "echo \"at $((40 + 2)) $HOME\"; exit\n", "at 42 "+l.dir)
}

// shell opens a terminal, not for a page of another site, and sees whether it
// says something after some typing.
func (l *lab) shell(path, cookie, types, want string) {
	l.t.Helper()
	s := httptest.NewServer(l)
	defer s.Close()
	dial := func(origin string) (*websocket.Conn, *http.Response, error) {
		h := http.Header{"Cookie": {cookie}, "X-Forwarded-Host": {playerName}, "Origin": {origin}}
		return websocket.Dial(context.Background(), s.URL+path, &websocket.DialOptions{HTTPHeader: h})
	}
	if _, r, err := dial("https://hv.lab.example"); err == nil || r.StatusCode != http.StatusForbidden {
		l.t.Error("another site gets a root shell", err)
	}
	conn, _, err := dial(s.URL)
	if err != nil {
		l.t.Fatal(err)
	}
	defer conn.CloseNow() //nolint:errcheck // the end of the test
	if err := conn.Write(context.Background(), websocket.MessageBinary, []byte(types)); err != nil {
		l.t.Fatal(err)
	}
	var out strings.Builder
	for {
		_, data, err := conn.Read(context.Background())
		if err != nil {
			break
		}
		out.Write(data)
	}
	if !strings.Contains(out.String(), want) {
		l.t.Error(out.String())
	}
}

func TestRootTabs(t *testing.T) {
	l := newLab(t, func(dir string, c *config.Config) {
		withLogin(dir, c)
		c.RootTabs = true
		c.Machines = map[string]config.Machine{"vega": {Scripts: "root@vega.lab"}}
		c.LabTabs = []config.LabTab{{Type: "terminal", Cmd: "echo \"at $((40 + 2)) $HOME\""}}
	})
	l.wantStatus(401, l.get("/api/terminal"))
	cookie := l.do("GET", "/enter?t="+token, "", "X-Forwarded-Host", playerName).Header().Get("Set-Cookie")
	see := func(query string) {
		t.Helper()
		l.wantStatus(404, l.do("GET", "/api/terminal"+query, "", "Cookie", cookie))
	}
	// Only what a tab has.
	for _, query := range []string{"?machine=vega", "?cmd=id", "?cmd=su+-+student", "?machine=nowhere"} {
		see(query)
	}
	l.shell(l.tabs(0)[1].URL, cookie, "echo \"at $((40 + 2)) $HOME\"; exit\n", "at 42 "+l.dir)
	l.shell(l.tabs(len(l.runner.Chapters))[0].URL, cookie, "", "at 42 "+l.dir)
	// The editor, which may also save.
	write(t, l.dir+"/app/x", "one")
	edit := func(status int, method, what, body string) map[string]any {
		t.Helper()
		return l.wantStatus(status, l.do(method, "/api/files/"+what, body, "Cookie", cookie, "X-Rodeo-Player", "1")).json()
	}
	const folder = "?machine=kvm-host&root=~/app"
	l.wantStatus(401, l.do("PUT", "/api/files/file"+folder+"&path=x", "{}", "X-Rodeo-Player", "1"))
	l.wantStatus(403, l.do("GET", "/api/files/list"+folder, "", "Cookie", cookie))
	edit(200, "GET", "list"+folder, "")
	version := edit(200, "GET", "file"+folder+"&path=x", "")["version"]
	edit(200, "PUT", "file"+folder+"&path=x", fmt.Sprintf(`{"text": "two", "version": "%s"}`, version))
	if raw, _ := os.ReadFile(l.dir + "/app/x"); string(raw) != "two" {
		t.Errorf("%q", raw)
	}
	for _, other := range []string{"?machine=kvm-host&root=/etc", "?machine=vega&root=~/app", "?machine=root@vega.lab&root=~/app", "?root=~/app"} {
		edit(404, "GET", "list"+other, "")
	}
	l.cfg.RootTabs = false
	see("")
	edit(404, "GET", "list"+folder, "")
}

func TestALabWithoutChapters(t *testing.T) {
	l := newLab(t, func(dir string, c *config.Config) {
		c.TrackDir, c.Track, c.GuideURL, c.CredentialsFile = dir+"/empty", false, "https://guide.example/", dir+"/credentials.json"
		c.LabTabs = []config.LabTab{{Title: "Rancher", Port: ptr(8443)}, {Title: "Terminal", Type: "terminal"}}
		write(t, dir+"/empty/README.md", "")
		write(t, dir+"/credentials.json", `[{"label": "Rancher", "user": "admin", "password": "pw"}]`)
	})
	s := l.state(track.Original)
	if s.Chapters == nil || len(s.Chapters) != 0 || s.GuideURL == "" || !s.Credentials || len(s.Tabs) != 2 || s.Tabs[0].URL != "https://hv.lab.example/" {
		t.Errorf("%+v", s)
	}
	if got := l.get("/api/credentials").Body.String(); got != `{"credentials":[{"label":"Rancher","user":"admin","password":"pw"}]}` {
		t.Error(got)
	}
	if h := l.health.get(); h.Setup != "done" || len(h.Items) != 2 {
		t.Errorf("%+v", h)
	}
	for _, action := range []string{"enter", "check", "next"} {
		l.wantStatus(409, l.post("/api/"+action, ""))
	}
	l.wantStatus(404, l.get("/api/chapter/0"))
	write(t, l.dir+"/credentials.json", "not json")
	if got := l.get("/api/credentials").Body.String(); got != `{"credentials":[]}` {
		t.Error(got)
	}
}

func TestCredentialsFromVariables(t *testing.T) {
	l := newLab(t, func(_ string, c *config.Config) {
		c.Machines = map[string]config.Machine{"vega": {}}
		c.CredentialVariables = []config.CredentialVariables{
			{Label: "Rancher", User: "ADMIN", Password: "PW"},
			{Label: "Harbor", Machine: "vega", User: "ADMIN", Password: "PW"},
		}
	})
	want := func(list string) {
		t.Helper()
		if got := l.get("/api/credentials").Body.String(); got != `{"credentials":[`+list+`]}` {
			t.Error(got)
		}
		if got := l.state(track.Original).Credentials; got != (list != "") {
			t.Errorf("credentials: %v in the state", got)
		}
	}
	set := func(machine string, values map[string]string) {
		t.Helper()
		if err := vars.Set(l.dir+"/state/vars.json", machine, values); err != nil {
			t.Fatal(err)
		}
	}
	want("")
	set("kvm-host", map[string]string{"ADMIN": "admin"})
	want("") // no password yet
	set("vega", map[string]string{"ADMIN": "harbor", "PW": ""})
	want("")
	set("kvm-host", map[string]string{"PW": "one"})
	want(`{"label":"Rancher","user":"admin","password":"one"}`) // and not for vega
	set("vega", map[string]string{"PW": "two"})
	want(`{"label":"Rancher","user":"admin","password":"one"},{"label":"Harbor","user":"harbor","password":"two"}`)

	l.cfg.CredentialsFile = l.dir + "/credentials.json"
	write(t, l.cfg.CredentialsFile, `[{"label": "Fixed", "user": "a", "password": "b"}]`)
	set("vega", map[string]string{"PW": ""})
	want(`{"label":"Fixed","user":"a","password":"b"},{"label":"Rancher","user":"admin","password":"one"}`)
}

func TestTabAddresses(t *testing.T) {
	l := newLab(t, func(dir string, c *config.Config) {
		write(t, dir+"/track/01-one/assignment.md", "no tabs")
		tab := func(kind, host, path string) config.LabTab {
			return config.LabTab{Type: kind, Port: ptr(8443), Hostname: host, Path: path}
		}
		c.Machines = map[string]config.Machine{"sles": {Student: "sles@192.168.122.9"}}
		c.TerminalURL, c.TabURLs["sles:8443"] = "/terminal", "https://sles.lab.example/"
		c.TabURLs["rancher.sles:8443"] = "https://rancher.lab.example/"
		c.LabTabs = []config.LabTab{
			tab("service", "", "/gitea/x?y=1"), tab("service", "", "/"), tab("service", "", "//evil.example/x"), tab("service", "", `/a"onload=x`),
			tab("code", "sles", "/srv/www"), tab("code", "", ""), tab("service", "sles", ""),
			tab("terminal", "", ""), tab("terminal", "sles", ""), tab("terminal", "kvm-host", ""), tab("terminal", "sles", ""),
			{Type: "service", Port: ptr(1)}, {Type: "service"}, {Type: "website"},
			tab("browser", "rancher.sles", "/dashboard"), tab("website", "other.sles", ""),
		}
	})
	want := []string{
		"https://hv.lab.example/gitea/x?y=1", "https://hv.lab.example/", "https://hv.lab.example/", "https://hv.lab.example/",
		"/files?machine=sles%40192.168.122.9&root=%2Fsrv%2Fwww", "/files?machine=&root=%2F", "https://sles.lab.example/",
		"/terminal", "/terminal?machine=sles%40192.168.122.9", "/terminal?shell=2", "/terminal?machine=sles%40192.168.122.9&shell=2", "", "", "",
		"https://rancher.lab.example/dashboard", "",
	}
	for i, tab := range l.tabs(0) {
		if tab.URL != want[i] {
			t.Errorf("tab %d: %q, want %q", i, tab.URL, want[i])
		}
	}
	// With root terminals: root's, unless root has no way in there.
	l.cfg.RootTabs = true
	l.cfg.Machines["vega"] = config.Machine{Scripts: "root@vega.lab"}
	l.cfg.LabTabs = append(l.cfg.LabTabs, config.LabTab{Type: "terminal", Hostname: "vega"}, config.LabTab{Type: "terminal", Hostname: "vega", Cmd: "su - student"})
	for i, want := range map[int]string{
		7: "/api/terminal", 8: "/terminal?machine=sles%40192.168.122.9", 9: "/api/terminal?machine=kvm-host",
		4: "/files?machine=sles%40192.168.122.9&root=%2Fsrv%2Fwww", 5: "/api/files?machine=&root=%2F", 16: "/api/terminal?machine=vega", 17: "/api/terminal?cmd=su+-+student&machine=vega",
	} {
		if got := l.tabs(0)[i].URL; got != want {
			t.Errorf("tab %d: %q, want %q", i, got, want)
		}
	}
	l.cfg.FilesURL = ""
	if got := l.tabs(0)[4].URL; got != "" {
		t.Error("no files service, yet", got)
	}
}

func TestHealth(t *testing.T) {
	l := newLab(t, func(_ string, c *config.Config) {
		c.Probes = map[string]string{"8443": "https://10.0.0.10/down", "terminal": "http://127.0.0.1:7681/", "editor": ""}
	})
	var probes atomic.Int32
	l.health.probe = func(p config.Probe) bool { probes.Add(1); return !strings.HasSuffix(p.Address, "down") }
	for range 2 { // the second comes from the first
		if got := l.get("/api/health").Body.String(); got != `{"checked":true,"ready":false,"items":[{"name":"Harvester","ok":false},{"name":"Terminal","ok":true},{"name":"Files","ok":null}],"setup":"waiting","chapter":0}` {
			t.Error(got)
		}
	}
	if probes.Load() != 2 {
		t.Error("probed", probes.Load())
	}
	l.cfg.Probes = nil
	if h := l.health.look(); h.Checked || h.Ready {
		t.Errorf("%+v", h)
	}
}

func TestProbe(t *testing.T) {
	status := 200
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(status) }))
	for code, want := range map[int]bool{200: true, 401: true, 404: true, 500: false, 503: false} {
		if status = code; probe(config.Probe{Address: s.URL}) != want {
			t.Error(code)
		}
	}
	s.Close()
	if probe(config.Probe{Address: s.URL}) || probe(config.Probe{Address: ":"}) {
		t.Error("nothing answers there")
	}
}

func TestListenOnLoopbackOnly(t *testing.T) {
	for _, host := range []string{"0.0.0.0", "", "192.0.2.1", "example.com"} {
		if l, err := Listen(host, 0); err == nil {
			_ = l.Close()
			t.Errorf("listens on %q", host)
		}
	}
	l, err := Listen("127.0.0.1", 0)
	if err != nil {
		t.Fatal(err)
	}
	_ = l.Close()
}

// ask makes a request to one of the lab's names.
func (l *lab) ask(host, path, cookie string, headers ...string) answer {
	headers = append(headers, "X-Forwarded-Host", host)
	if cookie != "" {
		headers = append(headers, "Cookie", cookie)
	}
	return l.do("GET", path, "", headers...)
}

func (l *lab) cookie(a answer) string {
	l.t.Helper()
	raw := a.Header().Get("Set-Cookie")
	for _, part := range []string{"rodeo_player=", "Path=/", "Max-Age=86400", "HttpOnly", "Secure", "SameSite=Lax"} {
		if !strings.Contains(raw, part) {
			l.t.Fatalf("cookie %q lacks %s", raw, part)
		}
	}
	if strings.Contains(raw, "Domain") {
		l.t.Error("the cookie would reach other labs")
	}
	value, _, _ := strings.Cut(raw, ";")
	return value
}

func (l *lab) location(a answer, host, path string) url.Values {
	l.t.Helper()
	u, err := url.Parse(l.wantStatus(302, a).Header().Get("Location"))
	if err != nil || u.Host != host || u.Path != path || a.Header().Get("Referrer-Policy") != "no-referrer" {
		l.t.Fatalf("goes to %v: %v", u, err)
	}
	return u.Query()
}

func TestTheLock(t *testing.T) {
	l := newLab(t, withLogin)
	for _, path := range []string{"/", "/api/state", "/static/index-1.js", "/assets/x.png", "/_auth", "/enter", "/enter?t=nope", "/auth/hop?to=hv", "/.rodeo/auth?ticket=1.a"} {
		if a := l.wantStatus(401, l.ask(playerName, path, "")); a.Header().Get("Set-Cookie") != "" || !strings.Contains(a.Body.String(), "needs its link") {
			t.Error(path, a.Header())
		}
	}
	l.wantStatus(200, l.ask(playerName, "/healthz", ""))
	if e := l.wantStatus(401, l.post("/api/enter", "")).json(); e["error"] == "" {
		t.Error(e)
	}
	in := l.ask(playerName, "/enter?t="+token, "")
	l.location(in, "", "/")
	cookie := l.cookie(in)
	l.wantStatus(200, l.ask(playerName, "/api/state", cookie))
	l.wantStatus(200, l.ask(playerName, "/_auth", cookie))
	l.wantStatus(200, l.ask("LAB.example:443", "/_auth", cookie))
	l.wantStatus(202, l.do("POST", "/api/enter", "", "X-Rodeo-Player", "1", "Cookie", cookie))
	l.settle()
}

// settle waits for the move that was just started.
func (l *lab) settle() {
	for l.state(track.Original).Busy != nil {
		time.Sleep(10 * time.Millisecond)
	}
}

func TestTheHopToAProduct(t *testing.T) {
	l := newLab(t, withLogin)
	player := l.cookie(l.ask(playerName, "/enter?t="+token, ""))

	hop := l.location(l.ask(hvName, "/_auth", "", "X-Forwarded-Uri", "/dashboard/x?a=b&c=%20"), playerName, "/auth/hop")
	l.wantStatus(401, l.ask(playerName, "/auth/hop?"+hop.Encode(), ""))
	back := l.location(l.ask(playerName, "/auth/hop?"+hop.Encode(), player), hvName, "/.rodeo/auth")
	l.wantStatus(401, l.ask(raName, "/.rodeo/auth?"+back.Encode(), ""))
	done := l.wantStatus(302, l.ask(hvName, "/.rodeo/auth?"+back.Encode(), ""))
	if to := done.Header().Get("Location"); to != "/dashboard/x?a=b&c=%20" {
		t.Error(to)
	}
	hv := l.cookie(done)
	l.wantStatus(200, l.ask(hvName, "/_auth", hv))
	l.wantStatus(302, l.ask(raName, "/_auth", hv))
	l.wantStatus(401, l.ask(playerName, "/api/state", hv))

	for _, to := range []string{"player", "evil.example", ""} {
		l.wantStatus(401, l.ask(playerName, "/auth/hop?to="+to, player))
	}
	for _, away := range []string{"//evil.example/", "/\\evil.example", "/\t/evil.example", "/\n/evil.example", "https://evil.example", "", "/é"} {
		back.Set("r", away)
		if to := l.ask(hvName, "/.rodeo/auth?"+back.Encode(), "").Header().Get("Location"); to != "/" {
			t.Errorf("%q leads to %q", away, to)
		}
	}
}

func TestTheHopOnAnotherPort(t *testing.T) {
	l := newLab(t, func(dir string, c *config.Config) {
		withLogin(dir, c)
		c.Front.PublicPort = 8443
	})
	const port = ":8443"
	player := l.cookie(l.ask(playerName+port, "/enter?t="+token, ""))
	hop := l.location(l.ask(hvName+port, "/_auth", "", "X-Forwarded-Uri", "/x"), playerName+port, "/auth/hop")
	back := l.location(l.ask(playerName+port, "/auth/hop?"+hop.Encode(), player), hvName+port, "/.rodeo/auth")
	hv := l.cookie(l.wantStatus(302, l.ask(hvName+port, "/.rodeo/auth?"+back.Encode(), "")))
	l.wantStatus(200, l.ask(hvName+port, "/_auth", hv))
}

func TestTooManyWrongLinks(t *testing.T) {
	l := newLab(t, withLogin)
	for range 20 {
		l.wantStatus(401, l.ask(playerName, "/enter?t=nope", "", "X-Forwarded-For", "1.1.1.1, 203.0.113.7"))
	}
	// Even with the right link now: a bot learns nothing from it.
	l.wantStatus(429, l.ask(playerName, "/enter?t="+token, "", "X-Forwarded-For", "203.0.113.7"))
	l.wantStatus(302, l.ask(playerName, "/enter?t="+token, "", "X-Forwarded-For", "198.51.100.4"))
}

func TestProbeOfAPort(t *testing.T) {
	s := httptest.NewServer(http.NotFoundHandler())
	address := "tcp://" + s.Listener.Addr().String()
	if !probe(config.Probe{Address: address}) {
		t.Error("not up")
	}
	s.Close()
	if probe(config.Probe{Address: address}) {
		t.Error("still up")
	}
}

func TestHealthOfAnotherMachine(t *testing.T) {
	l := newLab(t, func(_ string, c *config.Config) {
		c.Machines = map[string]config.Machine{"vega": {Student: "vega"}}
		c.Probes = map[string]string{"terminal": "up", "vega:terminal": "down"}
	})
	l.runner.Chapters[0].Tabs = []track.Tab{{Title: "A", Type: "terminal"}, {Title: "B", Type: "terminal", Hostname: "vega"}}
	l.health.probe = func(p config.Probe) bool { return p.Address == "up" }
	if h := l.health.look(); !*h.Items[0].OK || *h.Items[1].OK || h.Ready {
		t.Errorf("%+v", h)
	}
}

func TestProbeAsksForTheSite(t *testing.T) {
	// As a cluster's ingress: 404 for a name it does not know, 503 for a site that is down.
	ingress := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Host {
		case "up.lab.example":
		case "down.lab.example":
			w.WriteHeader(http.StatusServiceUnavailable)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer ingress.Close()
	for host, want := range map[string]bool{"up.lab.example": true, "down.lab.example": false, "": true} {
		if got := probe(config.Probe{Address: ingress.URL, Host: host}); got != want {
			t.Errorf("%q: %v", host, got)
		}
	}
}

func TestProbeOfASiteWithItsOwnName(t *testing.T) {
	asked := ""
	ingress := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		asked = r.TLS.ServerName + " " + r.Host + r.URL.Path
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/login", http.StatusFound)
			return
		}
		http.Redirect(w, r, "https://harbor.lan/", http.StatusFound) // a name that nobody here knows
	}))
	defer ingress.Close()
	if !probe(config.Probe{Address: ingress.URL, Host: "harbor.lan", TLS: "harbor.lan"}) || asked != "harbor.lan harbor.lan/login" {
		t.Error("asked for", asked)
	}
}

func TestLanguages(t *testing.T) {
	const front = "---\ntitle: %s\ntabs: [{title: H, type: service}, {title: Consola, type: terminal}, {title: F, type: code}]\n---\n%s\n"
	l := newLab(t, func(dir string, _ *config.Config) {
		for _, lang := range []string{"es", "pt-br", "zh", "zh-tw"} {
			write(t, dir+"/track/languages/"+lang+"/01-one/assignment.md", fmt.Sprintf(front, "In "+lang, `Hola [[ Instruqt-Var key="PW" hostname="kvm-host" ]]`))
		}
	})
	if err := l.runner.SetVariables(map[string]string{"PW": "pw-1"}); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct{ query, accept, want string }{
		{"", "", "en"},
		{"", "es-MX,es;q=0.9,en;q=0.8", "es"},
		{"", "en-GB,en;q=0.9,es;q=0.8", "en"},
		{"", "nl,en;q=0.5,es;q=0.4", "en"},
		{"", "nl", "en"},
		{"", "pt-BR", "pt-br"},
		{"", "zh-CN", "zh"},
		{"", "zh-TW,zh;q=0.9", "zh-tw"},
		{"", "zh-HK", "zh-tw"},
		{"", "%$;;", "en"},
		{"?language=es", "en", "es"},
		{"?language=en", "es", "en"},
		{"?language=xx", "es", "es"}, // chosen in an earlier lab at this address
	} {
		s := l.wantStatus(200, l.do("GET", "/api/state"+c.query, "", "Accept-Language", c.accept)).json()
		title := s["chapters"].([]any)[0].(map[string]any)["title"]
		if s["language"] != c.want || (title == "Chapter 1") != (c.want == "en") || len(s["languages"].([]any)) != 5 {
			t.Errorf("%+v: %v, %v, %v", c, s["language"], title, s["languages"])
		}
	}
	c := l.wantStatus(200, l.get("/api/chapter/0?language=es")).json()
	tab := c["tabs"].([]any)[1].(map[string]any)
	if c["language"] != "es" || !strings.Contains(fmt.Sprint(c["body"]), "Hola") || !strings.Contains(fmt.Sprint(c["body"]), "pw-1") || tab["title"] != "Consola" || tab["url"] != "/terminal/" || c["check"] != true {
		t.Error(c)
	}
	write(t, l.dir+"/ok-1", "")
	l.moves("enter", "")
	l.moves("check", "")
	if c := l.wantStatus(200, l.get("/api/chapter/1?language=es")).json(); c["language"] != "en" || c["title"] != "Chapter 2" {
		t.Error(c)
	}
	l.wantStatus(404, l.get("/api/chapter/2?language=es"))
}

func TestOneLanguage(t *testing.T) {
	l := newLab(t, nil)
	s := l.wantStatus(200, l.do("GET", "/api/state?language=es", "", "Accept-Language", "es")).json()
	if s["language"] != "en" || len(s["languages"].([]any)) != 0 {
		t.Error(s["language"], s["languages"])
	}
}
