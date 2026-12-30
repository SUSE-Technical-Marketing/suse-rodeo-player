package runner

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
	"sync"
	"syscall"
	"time"
)

// result of one command.
type result struct {
	code     int // -N when signal N ended it
	output   string
	timedOut bool
	took     time.Duration
}

// tail keeps the end of what is written to it, and counts the rest. It can be
// read meanwhile.
type tail struct {
	max   int
	mu    sync.Mutex
	data  []byte
	total int
}

func (t *tail) Write(p []byte) (int, error) {
	t.mu.Lock()
	defer t.mu.Unlock()
	t.total += len(p)
	t.data = append(t.data, p...)
	if len(t.data) > 2*t.max {
		t.data = append([]byte(nil), t.data[len(t.data)-t.max:]...)
	}
	return len(p), nil
}

func (t *tail) String() string {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.total <= t.max {
		return strings.ToValidUTF8(string(t.data), "\uFFFD")
	}
	kept := t.data[len(t.data)-t.max:]
	return fmt.Sprintf("[... %d bytes truncated ...]\n%s", t.total-t.max, strings.ToValidUTF8(string(kept), "\uFFFD"))
}

// run executes argv in a session of its own and waits until it and everything
// that still holds its output are done. At the timeout the whole group is killed.
func run(argv []string, dir string, env []string, timeout time.Duration, output *tail) (result, error) {
	start := time.Now()
	r, w, err := os.Pipe()
	if err != nil {
		return result{}, err
	}
	cmd := exec.Command(argv[0], argv[1:]...) //nolint:gosec // the track's own scripts
	cmd.Dir, cmd.Env = dir, env
	cmd.Stdout, cmd.Stderr = w, w
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true}
	err = cmd.Start()
	_ = w.Close()
	if err != nil {
		_ = r.Close()
		return result{}, err
	}

	drained := make(chan struct{})
	go func() {
		_, _ = io.Copy(output, r)
		close(drained)
	}()

	var res result
	select {
	case <-drained:
	case <-time.After(timeout):
		res.timedOut = true
	}
	exited := make(chan error, 1)
	go func() { exited <- cmd.Wait() }()
	if !res.timedOut {
		// It closed its output, and may still be at work.
		select {
		case err = <-exited:
		case <-time.After(timeout - time.Since(start)):
			res.timedOut = true
		}
	}
	if res.timedOut {
		_ = syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL)
		err = <-exited
		// A process that left the group can hold the output open for ever.
		select {
		case <-drained:
		case <-time.After(2 * time.Second):
		}
	}
	_ = r.Close()
	<-drained

	var exit *exec.ExitError
	if err != nil && !errors.As(err, &exit) {
		return result{}, err
	}
	res.code = cmd.ProcessState.ExitCode()
	if status, ok := cmd.ProcessState.Sys().(syscall.WaitStatus); ok && status.Signaled() {
		res.code = -int(status.Signal())
	}
	res.output, res.took = output.String(), time.Since(start)
	return res, nil
}
