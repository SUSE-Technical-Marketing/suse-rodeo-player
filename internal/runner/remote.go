package runner

import (
	"bufio"
	"bytes"
	"context"
	_ "embed" // the scripts below
	"encoding/base64"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/config"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/machine"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/track"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/vars"
)

var (
	//go:embed remote.sh
	remoteScript string
	//go:embed agent.sh
	remoteAgent string
	//go:embed fail-message.sh
	failMessage string
)

// How long ssh may take to end after the script did: a program the script left
// behind can hold the connection open.
const goodbye = 2 * time.Second

// runRemote runs the script on its machine, another one than this. Everything goes over
// the one ssh connection, see remote.sh: the script and its variables, so that
// none shows in a process list, and its calls of `agent`: all variables are here.
func (r *Runner) runRemote(m config.Machine, s track.Script, timeout time.Duration) (result, error) {
	start := time.Now()
	text, err := os.ReadFile(filepath.Clean(s.Path))
	if err != nil {
		return result{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	argv := machine.SSH(r.ssh, m.Scripts, machine.Quote("sh", "-c", remoteScript), "-T", "-o", "LogLevel=ERROR", "-o", "ControlPath=none")
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...) //nolint:gosec // the address was checked with the configuration
	output := &tail{max: r.maxOutput}
	cmd.Stderr, cmd.Env, cmd.WaitDelay = output, r.env, goodbye
	in, inErr := cmd.StdinPipe()
	out, outErr := cmd.StdoutPipe()
	if err := errors.Join(inErr, outErr, cmd.Start()); err != nil {
		return result{}, err
	}

	code, ended := r.serve(s.Machine, in, bufio.NewReader(out), bundle(environment(m), string(text), remoteAgent, failMessage))
	timedOut := !ended && ctx.Err() != nil
	_ = in.Close()
	hurry := time.AfterFunc(goodbye, cancel)
	defer hurry.Stop()
	_ = cmd.Wait() // the script's own end is what counts

	res := result{code: code, output: output.String(), timedOut: timedOut, took: time.Since(start)}
	if !ended && !timedOut {
		res.output += "\n[rodeo player] the connection to this machine failed\n"
	}
	return res, nil
}

// serve sends the bundle to the machine and answers its script's questions until
// that ends. It returns false when the connection went first.
func (r *Runner) serve(name string, in io.Writer, out *bufio.Reader, bundle []byte) (code int, ended bool) {
	const lost = 255 // as ssh has it
	if _, err := in.Write(bundle); err != nil {
		return lost, false
	}
	for {
		line, err := out.ReadString('\n')
		if err != nil {
			return lost, false
		}
		switch words := strings.Fields(line); {
		case len(words) == 2 && words[0] == "exit":
			if code, err := strconv.Atoi(words[1]); err == nil {
				return code, true
			}
		case len(words) >= 2 && words[0] == "ask":
			if _, err := in.Write(r.answer(name, words[1], words[2:])); err != nil {
				return lost, false
			}
		}
	}
}

func (r *Runner) answer(name, to string, words []string) []byte {
	args := make([]string, len(words))
	for i, w := range words {
		raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(w, "."))
		if err != nil {
			return fmt.Appendf(nil, "%s 2 . .\n", to)
		}
		args[i] = string(raw)
	}
	var stdout, stderr bytes.Buffer
	code := vars.Agent(r.varsFile, name, args, &stdout, &stderr)
	encode := base64.StdEncoding.EncodeToString
	return fmt.Appendf(nil, "%s %d .%s .%s\n", to, code, encode(stdout.Bytes()), encode(stderr.Bytes()))
}

// environment is what the script gets besides what logging in gives: a file for
// the shell to read.
func environment(m config.Machine) string {
	all := map[string]string{"PATH": systemPath, "LANG": "C.UTF-8"}
	maps.Copy(all, m.Environment)
	var b strings.Builder
	for _, k := range slices.Sorted(maps.Keys(all)) {
		fmt.Fprintf(&b, "export %s=%s\n", k, machine.Quote(all[k]))
	}
	return b.String()
}

func bundle(files ...string) []byte {
	var b bytes.Buffer
	for _, f := range files {
		fmt.Fprintf(&b, "%d\n%s", len(f), f)
	}
	return b.Bytes()
}
