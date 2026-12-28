package terminal

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/creack/pty"
)

const (
	// How long to go on reading once the shell has ended: a job it left behind
	// can hold the terminal open for ever.
	lastWords = 300 * time.Millisecond
	// How long a shell may take to end after a hangup.
	patience = 3 * time.Second
)

// Bash on SLES, Leap and Tumbleweed has bracketed paste off, so of a paste of
// several lines it runs all but the last at once. The student's own settings
// come last.
const inputrc = `$include /etc/inputrc
set enable-bracketed-paste on
$include ~/.inputrc
`

// shell is a login shell on a terminal of its own.
type shell struct {
	tty   *os.File
	cmd   *exec.Cmd
	ended atomic.Bool
	gone  chan struct{} // closed when it has ended
	hang  sync.Once
}

func start(dir string, cols, rows uint16) (*shell, error) {
	// Each time again: old temporary files get cleaned up.
	settings := filepath.Join(dir, "inputrc")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return nil, err
	}
	if err := os.WriteFile(settings, []byte(inputrc), 0o600); err != nil {
		return nil, err
	}
	cmd := exec.Command("/bin/bash", "-l")
	cmd.Dir = os.Getenv("HOME")
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "SHELL=/bin/bash", "INPUTRC="+settings)
	tty, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: cols, Rows: rows})
	if err == nil {
		tty, err = pollable(tty)
	}
	if err != nil {
		return nil, err
	}
	s := &shell{tty: tty, cmd: cmd, gone: make(chan struct{})}
	go func() {
		_ = cmd.Wait() // how it ended is the student's business
		s.ended.Store(true)
		_ = tty.SetReadDeadline(time.Now().Add(lastWords))
		close(s.gone)
	}()
	return s, nil
}

// pollable reopens the terminal so that deadlines work, and closing it ends a
// read. The pty package leaves it in blocking mode, where neither does.
func pollable(tty *os.File) (*os.File, error) {
	defer tty.Close() //nolint:errcheck // the copy stays
	fd, err := syscall.Dup(int(tty.Fd()))
	if err != nil {
		return nil, err
	}
	syscall.CloseOnExec(fd)
	if err := syscall.SetNonblock(fd, true); err != nil {
		return nil, err
	}
	return os.NewFile(uintptr(fd), tty.Name()), nil
}

func (s *shell) Read(p []byte) (int, error) {
	if s.ended.Load() {
		_ = s.tty.SetReadDeadline(time.Now().Add(lastWords))
	}
	return s.tty.Read(p)
}

func (s *shell) Write(p []byte) (int, error) { return s.tty.Write(p) }

func (s *shell) resize(cols, rows uint16) {
	// Not with pty.Setsize: that puts it back in blocking mode.
	size := pty.Winsize{Cols: cols, Rows: rows}
	conn, err := s.tty.SyscallConn()
	if err != nil {
		return // it has just ended
	}
	_ = conn.Control(func(fd uintptr) {
		_, _, _ = syscall.Syscall(syscall.SYS_IOCTL, fd, syscall.TIOCSWINSZ, uintptr(unsafe.Pointer(&size))) //nolint:gosec // how ioctl works
	})
}

// hangUp ends the shell and what runs in its foreground, as closing a terminal
// window does. What was started with nohup stays.
func (s *shell) hangUp() {
	s.hang.Do(func() {
		_ = s.tty.Close()
		_ = s.cmd.Process.Signal(syscall.SIGHUP)
		go func() {
			select {
			case <-s.gone:
			case <-time.After(patience):
				_ = s.cmd.Process.Kill()
			}
		}()
	})
}
