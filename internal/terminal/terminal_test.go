package terminal

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strconv"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/coder/websocket"
)

// page is a browser's side of a terminal, with a home for its shell.
type page struct {
	t     *testing.T
	conn  *websocket.Conn
	home  string
	out   strings.Builder
	quiet bool // sends no acks
}

func open(t *testing.T) *page {
	t.Helper()
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("VTE_VERSION", "") // no extras for the terminal the tests are run in
	if err := os.WriteFile(home+"/.bash_profile", []byte("PS1='ready> '; unset HISTFILE\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(Handler("ssh", t.TempDir()))
	t.Cleanup(s.Close)
	conn, _, err := websocket.Dial(context.Background(), s.URL+Path+"?cols=100&rows=30", nil)
	if err != nil {
		t.Fatal(err)
	}
	conn.SetReadLimit(-1)
	t.Cleanup(func() { _ = conn.CloseNow() })
	return &page{t: t, conn: conn, home: home}
}

func (p *page) send(kind websocket.MessageType, text string) {
	p.t.Helper()
	if err := p.conn.Write(context.Background(), kind, []byte(text)); err != nil {
		p.t.Fatal(err)
	}
}

func (p *page) types(text string) { p.t.Helper(); p.send(websocket.MessageBinary, text) }

// read takes one message.
func (p *page) read(wait time.Duration) error {
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	_, data, err := p.conn.Read(ctx)
	if err == nil {
		p.out.Write(data)
		if !p.quiet {
			p.send(websocket.MessageText, fmt.Sprintf(`{"ack": %d}`, len(data)))
		}
	}
	return err
}

// sees reads on until the shell has written text.
func (p *page) sees(text string) {
	p.t.Helper()
	for !strings.Contains(p.out.String(), text) {
		if err := p.read(10 * time.Second); err != nil {
			p.t.Fatalf("no %q in %q: %v", text, p.out.String(), err)
		}
	}
}

func eventually(t *testing.T, what string, ok func() bool) {
	t.Helper()
	for range 500 {
		if ok() {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Error("not in time:", what)
}

func (p *page) file(name string) string {
	raw, _ := os.ReadFile(p.home + "/" + name)
	return string(raw)
}

func TestAShellInTheHomeOfThePagesSize(t *testing.T) {
	p := open(t)
	p.sees("ready> ")
	p.types("echo $PWD:$TERM:$SHELL:$(stty size):$(shopt -q login_shell && echo login)\r")
	p.sees(p.home + ":xterm-256color:/bin/bash:30 100:login")
	p.send(websocket.MessageText, `{"cols": 70, "rows": 20}`)
	p.send(websocket.MessageText, `not JSON`)
	p.types("echo now $(stty size)\r")
	p.sees("now 20 70")
}

func TestAPasteWaitsForEnter(t *testing.T) {
	p := open(t)
	p.sees("\x1b[?2004h") // what tells the page to mark a paste
	p.types("\x1b[200~echo $((40+1))\recho $((40+2))\x1b[201~")
	time.Sleep(300 * time.Millisecond)
	p.types("\r")
	p.sees("42\r\n")
	// Some systems have the shell print marks of its own around each command.
	_, after, ran := strings.Cut(p.out.String(), "41\r\n")
	if between, _, _ := strings.Cut(after, "42\r\n"); !ran || strings.Contains(between, "ready> ") {
		t.Errorf("the first command ran before Enter: %q", p.out.String())
	}
}

func TestTheStudentsOwnSettingsWin(t *testing.T) {
	p := open(t)
	if err := os.WriteFile(p.home+"/.inputrc", []byte("set enable-bracketed-paste off\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	p.sees("ready> ")
	p.types("bash -c 'bind -v' | grep --color=never bracketed-paste\r")
	p.sees("set enable-bracketed-paste off")
}

func TestTheShellEnds(t *testing.T) {
	p := open(t)
	p.sees("ready> ")
	p.types("sleep 60 & disown; echo bye; exit\r") // the job still holds the terminal
	start := time.Now()
	for {
		if err := p.read(10 * time.Second); err != nil {
			if websocket.CloseStatus(err) != websocket.StatusNormalClosure || time.Since(start) > 3*time.Second {
				t.Error(time.Since(start), err)
			}
			break
		}
	}
	if !strings.Contains(p.out.String(), "\r\nbye") {
		t.Errorf("%q", p.out.String())
	}
}

func TestThePageGoes(t *testing.T) {
	p := open(t)
	p.types("echo $$ > shell; nohup sh -c 'echo $$ > kept; exec sleep 60' > /dev/null 2>&1 & sh -c 'echo $$ > front; exec sleep 60'\r")
	eventually(t, "the commands run", func() bool { return p.file("front") != "" && p.file("kept") != "" })
	pid := func(name string) int { n, _ := strconv.Atoi(strings.TrimSpace(p.file(name))); return n }
	defer syscall.Kill(pid("kept"), syscall.SIGKILL)
	_ = p.conn.CloseNow()
	for _, name := range []string{"shell", "front"} {
		eventually(t, name+" ends", func() bool { return syscall.Kill(pid(name), 0) != nil })
	}
	if syscall.Kill(pid("kept"), 0) != nil {
		t.Error("nohup did not help")
	}
}

func TestOutputWaitsForThePage(t *testing.T) {
	p := open(t)
	p.sees("ready> ")
	p.quiet = true
	p.types("yes\r")
	// Read in the background: a read that times out would end the connection.
	messages := make(chan int, 1000)
	go func() {
		defer close(messages)
		for {
			_, data, err := p.conn.Read(context.Background())
			if err != nil {
				return
			}
			messages <- len(data)
		}
	}()
	flood := func() (total int) {
		for {
			select {
			case n := <-messages:
				total += n
			case <-time.After(500 * time.Millisecond):
				return total
			}
		}
	}
	const slack = 33 * 1024
	first := flood()
	if first < maxAhead-slack || first > maxAhead+slack {
		t.Fatal("sent without an ack:", first)
	}
	p.send(websocket.MessageText, fmt.Sprintf(`{"ack": %d}`, first))
	if second := flood(); second < maxAhead-slack || second > maxAhead+slack {
		t.Fatal("sent after an ack:", second)
	}
	p.types("\x03") // gets through while the output stands still
	p.send(websocket.MessageText, `{"ack": 1000000}`)
	if rest := flood(); rest > maxAhead/2 {
		t.Error("goes on after Ctrl+C:", rest)
	}
}

func TestALargePaste(t *testing.T) {
	p := open(t)
	p.sees("ready> ")
	text := bytes.Repeat([]byte("a line of sixty characters or so, as in a manifest, and more\n"), 5000)
	p.types("stty -echo; cat > big; stty echo; echo all $((1 + 1))\r")
	time.Sleep(200 * time.Millisecond)
	p.types(string(text) + "\x04")
	p.sees("all 2")
	if p.file("big") != string(text) {
		t.Error("it came through damaged:", len(p.file("big")), "of", len(text))
	}
}

func TestOtherSitesAreRefused(t *testing.T) {
	s := httptest.NewServer(Handler("ssh", t.TempDir()))
	defer s.Close()
	for origin, ok := range map[string]bool{"https://lab.example": true, "https://hv.lab.example": false, "https://evil.example": false, "null": false} {
		_, res, err := websocket.Dial(context.Background(), s.URL+Path, &websocket.DialOptions{Host: "lab.example", HTTPHeader: http.Header{"Origin": {origin}}})
		if (err == nil) != ok || (!ok && res.StatusCode != http.StatusForbidden) {
			t.Error(origin, err)
		}
	}
	if res, err := http.Get(s.URL + Path); err != nil || res.StatusCode < 400 {
		t.Error("answers a plain request", err)
	}
}

func TestAShellOnAnotherMachine(t *testing.T) {
	dir := t.TempDir()
	// It stays on this computer. "gone" cannot be reached.
	ssh := `#!/bin/bash
while [ $# -gt 2 ]; do shift; done
[ "$1" = root@vega ] || { echo "ssh: no route to $1"; exit 255; }
HOME=` + dir + ` SHELL=/bin/bash exec sh -c "$2"
`
	if err := os.WriteFile(dir+"/ssh", []byte(ssh), 0o700); err != nil { //nolint:gosec // it is run
		t.Fatal(err)
	}
	if err := os.WriteFile(dir+"/.bash_profile", []byte("cd; PS1='vega> '; unset HISTFILE\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(Handler(dir+"/ssh", t.TempDir()))
	defer s.Close()
	dial := func(machine string) *page {
		conn, _, err := websocket.Dial(context.Background(), s.URL+Path+"?machine="+machine, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = conn.CloseNow() })
		return &page{t: t, conn: conn, home: dir}
	}
	p := dial("root@vega")
	p.sees("\x1b[?2004h") // pastes wait for Enter there too
	p.types("echo $PWD:$(shopt -q login_shell && echo login)\r")
	p.sees(dir + ":login")

	p = dial("gone")
	p.sees("no route to gone")
	for {
		if err := p.read(10 * time.Second); err != nil {
			if websocket.CloseStatus(err) != websocket.StatusInternalError {
				t.Error(err)
			}
			break
		}
	}
	if _, res, err := websocket.Dial(context.Background(), s.URL+Path+"?machine=-oProxyCommand=x", nil); err == nil || res.StatusCode != http.StatusBadRequest {
		t.Error("a bad name", err)
	}
}
