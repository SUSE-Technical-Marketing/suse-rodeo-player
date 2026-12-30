package terminal

import (
	"errors"
	"log/slog"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"
	"unsafe"

	"github.com/creack/pty"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/machine"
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
	tty *os.File
	cmd *exec.Cmd
	// remote is whether it goes through ssh.
	remote bool
	ended  atomic.Bool
	gone   chan struct{} // closed when it has ended
	hang   sync.Once
}

// here is the command for a shell on this host.
func here(which Shell) *exec.Cmd {
	cmd := exec.Command("/bin/bash", "-l")
	cmd.Dir = which.Home
	settings := filepath.Join(which.Dir, "inputrc")
	// Each time again: old temporary files get cleaned up. Without it the shell
	// works too, but for pastes.
	if err := errors.Join(os.MkdirAll(which.Dir, 0o700), os.WriteFile(settings, []byte(inputrc), 0o600)); err != nil {
		slog.Warn("no settings for the shell", "error", err)
	}
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "SHELL=/bin/bash", "INPUTRC="+settings, "HOME="+which.Home)
	return cmd
}

// login starts the account's own shell, with the same settings as here, or the
// command that is its second argument. Whoever root becomes with "su -" gets
// them too, so root has them where everyone can read them.
const login = `
if [ "$(id -u)" = 0 ]; then d=/run/rodeo-player; else d=${XDG_CACHE_HOME:-$HOME/.cache}/rodeo-player; fi
if (umask 022; mkdir -p "$d" && printf %s "$1" > "$d/inputrc"); then export INPUTRC="$d/inputrc"; fi 2> /dev/null
case $2 in
  "") exec "${SHELL:-/bin/bash}" -l ;;
  "su - "*) set -- "$1" "su -w INPUTRC - ${2#su - }" ;;
esac
exec "${SHELL:-/bin/bash}" -lc "$2"
`

func loginArgs(root *Root) []string {
	cmd := ""
	if root != nil {
		cmd = root.Cmd
	}
	return []string{"sh", "-c", login, "sh", inputrc, cmd}
}

// there is the command for a shell on another machine.
func there(which Shell) *exec.Cmd {
	argv := machine.SSH(which.SSH, which.Address, machine.Quote(loginArgs(which.Root)...), "-t", "-o", "LogLevel=ERROR", "-o", "ControlPath=none")
	cmd := exec.Command(argv[0], argv[1:]...) //nolint:gosec // see machine.Valid
	cmd.Env = append(os.Environ(), "TERM=xterm-256color")
	return cmd
}

// asRoot is the command for a shell of root's on this host. This service may be
// locked down, with most of the host read-only, and its children with it. So
// systemd starts the shell, as a session of its own, like a login on the console:
// without PAM, SELinux does not let it become another user.
func asRoot(which Shell) *exec.Cmd {
	env := append([]string{"TERM=xterm-256color", "SHELL=/bin/bash", "HOME=" + which.Home}, which.Root.Env...)
	args := loginArgs(which.Root)
	if !machine.Locked() {
		cmd := exec.Command(args[0], args[1:]...) //nolint:gosec // the track's author has root anyway
		cmd.Dir, cmd.Env = which.Home, append(os.Environ(), env...)
		return cmd
	}
	options := []string{"--pty", "--property=PAMName=login", "--working-directory=" + which.Home}
	for _, e := range env {
		options = append(options, "--setenv="+e)
	}
	args = machine.Outside(options, args...)
	cmd := exec.Command(args[0], args[1:]...) //nolint:gosec // as above
	// It would colour the background of its terminal, and change the title.
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "SYSTEMD_TINT_BACKGROUND=0", "SYSTEMD_ADJUST_TERMINAL_TITLE=0")
	return cmd
}

func start(cmd *exec.Cmd, cols, rows uint16) (*shell, error) {
	tty, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: cols, Rows: rows})
	if err == nil {
		tty, err = pollable(tty)
	}
	if err != nil {
		return nil, err
	}
	s := &shell{tty: tty, cmd: cmd, gone: make(chan struct{})}
	go func() {
		_ = cmd.Wait() // see lost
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

// lost waits for the shell to end, and reports whether it went with the
// connection to its machine: ssh has a code of its own for that.
func (s *shell) lost() bool {
	select {
	case <-s.gone:
		return s.remote && s.cmd.ProcessState.ExitCode() == 255
	case <-time.After(patience):
		return false
	}
}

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
