// Package terminal gives the page a shell over a websocket.
//
// One connection is one shell, on this host or, through ssh with the key of
// whoever this process runs as, on another machine. It starts in the home there, and gets a hangup
// when the connection ends. Binary messages are what the shell reads and
// writes. Text messages come from the page only, as JSON: {"cols", "rows"} when
// its size changes, and {"ack": n} for every n bytes it has shown. Without those
// a command like `yes` would fill the browser's memory, and Ctrl+C would come
// minutes too late.
package terminal

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"os/exec"
	"strconv"
	"sync"
	"time"

	"github.com/coder/websocket"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/machine"
)

// Path is where the terminal answers.
const Path = "/terminal"

const (
	maxAhead  = 512 * 1024 // bytes sent that the page has not shown yet
	maxInput  = 4 << 20    // one message, such as a large paste
	maxQueued = 1024       // messages the shell has not read yet
	pingEvery = 20 * time.Second
)

// Handler serves shells, on other machines with the ssh command given. dir is a
// folder of this service's own.
func Handler(ssh, dir string) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		address := r.URL.Query().Get("machine")
		if address != "" && !machine.Valid(address) {
			http.Error(w, "bad machine name", http.StatusBadRequest)
			return
		}
		Serve(w, r, Shell{SSH: ssh, Dir: dir, Address: address, Home: os.Getenv("HOME")})
	})
}

// Shell says which shell to serve. It has the rights of this process, or those
// of its ssh key on another machine.
type Shell struct {
	SSH     string // the ssh command
	Dir     string // a folder of this service's own
	Address string // the machine; "" = this host
	Home    string // on this host
	Root    *Root  // nil: a student's
}

// Root is a shell of root's.
type Root struct {
	Cmd string   // instead of that shell, "" = none
	Env []string // more of the environment on this host
}

// Serve gives this request a shell.
func Serve(w http.ResponseWriter, r *http.Request, which Shell) {
	query := r.URL.Query()
	// Accept refuses pages of other sites. The products count as such, though
	// their names lie so close that a browser sends the student's cookie along.
	conn, err := websocket.Accept(w, r, nil)
	if err != nil {
		return // it has answered
	}
	defer conn.CloseNow() //nolint:errcheck // closed already, or gone
	conn.SetReadLimit(maxInput)
	var command *exec.Cmd
	switch {
	case which.Address != "":
		command = there(which)
	case which.Root != nil:
		command = asRoot(which)
	default:
		command = here(which)
	}
	s, err := start(command, dimension(query.Get("cols"), 80), dimension(query.Get("rows"), 24))
	if err != nil {
		slog.Error("no shell", "error", err)
		_ = conn.Close(websocket.StatusInternalError, "the shell cannot start")
		return
	}
	s.remote = which.Address != ""
	(&session{conn: conn, shell: s, input: make(chan []byte, maxQueued), acked: make(chan struct{}, 1)}).run(r.Context())
}

func dimension(text string, otherwise int) uint16 {
	n, err := strconv.Atoi(text)
	if err != nil {
		n = otherwise
	}
	return uint16(min(max(n, 1), 1000)) //nolint:gosec // it fits
}

type session struct {
	conn  *websocket.Conn
	shell *shell
	input chan []byte

	mu    sync.Mutex
	ahead int
	acked chan struct{} // holds one signal: ahead went down
}

// run lasts until the shell ends or the page goes.
func (s *session) run(ctx context.Context) {
	ctx, gone := context.WithCancel(ctx)
	defer gone()
	defer s.shell.hangUp()
	context.AfterFunc(ctx, s.shell.hangUp) // ends a read that waits for output
	go func() {
		defer gone()
		s.receive(ctx)
	}()
	go s.feed(ctx)
	go s.ping(ctx, gone)

	buffer := make([]byte, 32*1024)
	for s.mayRead(ctx) {
		n, err := s.shell.Read(buffer)
		if n > 0 {
			s.mu.Lock()
			s.ahead += n
			s.mu.Unlock()
			if s.conn.Write(ctx, websocket.MessageBinary, buffer[:n]) != nil {
				return
			}
		}
		if err != nil {
			break
		}
	}
	switch {
	case ctx.Err() != nil:
	case s.shell.lost():
		_ = s.conn.Close(websocket.StatusInternalError, "the machine is away")
	default:
		_ = s.conn.Close(websocket.StatusNormalClosure, "the shell ended")
	}
}

// mayRead waits until the page has kept up. It returns false when the page is gone.
func (s *session) mayRead(ctx context.Context) bool {
	for {
		s.mu.Lock()
		ahead := s.ahead
		s.mu.Unlock()
		if ahead < maxAhead {
			return ctx.Err() == nil
		}
		select {
		case <-s.acked:
		case <-ctx.Done():
			return false
		}
	}
}

// receive reads the page's messages. It never waits for the shell, which may
// itself be waiting for an ack that is next in line.
func (s *session) receive(ctx context.Context) {
	for {
		kind, data, err := s.conn.Read(ctx)
		if err != nil {
			return
		}
		if kind == websocket.MessageBinary {
			select {
			case s.input <- data:
			default:
				_ = s.conn.Close(websocket.StatusPolicyViolation, "too much input")
				return
			}
			continue
		}
		var m struct{ Cols, Rows, Ack int }
		if json.Unmarshal(data, &m) != nil {
			continue
		}
		if m.Cols > 0 && m.Rows > 0 {
			s.shell.resize(uint16(min(m.Cols, 1000)), uint16(min(m.Rows, 1000))) //nolint:gosec // they fit
		}
		if m.Ack > 0 {
			s.mu.Lock()
			s.ahead = max(0, s.ahead-m.Ack)
			s.mu.Unlock()
			select {
			case s.acked <- struct{}{}:
			default:
			}
		}
	}
}

// feed hands the student's input to the shell.
func (s *session) feed(ctx context.Context) {
	for {
		select {
		case data := <-s.input:
			if _, err := s.shell.Write(data); err != nil {
				return
			}
		case <-ctx.Done():
			return
		}
	}
}

// ping notices a page that went without a word, and keeps the connection open
// through networks that drop silent ones.
func (s *session) ping(ctx context.Context, gone context.CancelFunc) {
	tick := time.NewTicker(pingEvery)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
			wait, cancel := context.WithTimeout(ctx, pingEvery)
			err := s.conn.Ping(wait)
			cancel()
			if err != nil {
				gone()
				return
			}
		case <-ctx.Done():
			return
		}
	}
}
