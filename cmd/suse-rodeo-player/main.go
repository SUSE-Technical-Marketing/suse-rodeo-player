// Command suse-rodeo-player serves a rodeo lab's page to its student.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"
	"strings"
	"time"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/account"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/config"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/files"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/front"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/runner"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/server"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/terminal"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/track"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/vars"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/web"
)

const usage = `usage: suse-rodeo-player COMMAND [OPTIONS]

  front     HTTPS for the lab's names, the login, and the lab's own websites
  serve     the lab's page and its API, on loopback
  student   the terminal and the files of the editor tabs, on loopback, as the student
  set       give the guide variables: a JSON object on standard input
  cleanup   run the track's own cleanup: before the lab is destroyed
  test      run every chapter's setup, check, solve, check and cleanup (solves the lab)
  version   print the version

COMMAND -h lists a command's options. The track's scripts also use "agent".
`

// version is set when a release is built.
var version = ""

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	args := os.Args[2:]
	var err error
	switch command := os.Args[1]; command {
	case "front":
		err = openFront(args)
	case "serve":
		err = serve(args)
	case "student":
		err = serveStudent(args)
	case "set":
		err = set(args)
	case "cleanup":
		err = cleanup(args)
	case "test":
		err = test(args)
	case "agent":
		os.Exit(vars.Agent(os.Getenv(vars.EnvFile), os.Getenv(vars.EnvMachine), os.LookupEnv, args, os.Stdout, os.Stderr))
	case "version", "--version":
		fmt.Println(versionText())
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "unknown command %q\n\n%s", command, usage)
		os.Exit(2)
	}
	if err != nil {
		if !errors.Is(err, errReported) {
			fmt.Fprintln(os.Stderr, "suse-rodeo-player:", err)
		}
		os.Exit(1)
	}
}

func versionText() string {
	if version != "" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		return info.Main.Version
	}
	return "unknown"
}

// options parses a command's flags. All commands but student read the configuration.
func options(name string, args []string, more func(*flag.FlagSet)) (*config.Config, error) {
	f := flag.NewFlagSet(name, flag.ExitOnError)
	path := f.String("config", "/etc/rodeo-player/config.json", "configuration `file`")
	if more != nil {
		more(f)
	}
	_ = f.Parse(args) // it exits
	if f.NArg() > 0 {
		return nil, fmt.Errorf("%s takes no arguments, only options: %q", name, f.Args())
	}
	return config.Load(*path)
}

func listenAndServe(l net.Listener, h http.Handler) error {
	fmt.Printf("listening on http://%s\n", l.Addr())
	s := &http.Server{Handler: h, ReadHeaderTimeout: 10 * time.Second, IdleTimeout: 2 * time.Minute}
	return s.Serve(l)
}

// openFront is the only part on the network, so it has no rights but to open its port.
func openFront(args []string) error {
	cfg, err := options("front", args, nil)
	if err != nil {
		return err
	}
	if err := account.Become(""); err != nil {
		return err
	}
	if err := front.Start(cfg); err != nil {
		return err
	}
	fmt.Printf("the lab is at %s, listening on %s\n", cfg.Origin(cfg.PublicName), cfg.Front.Listen)
	select {}
}

func serve(args []string) error {
	cfg, err := options("serve", args, nil)
	if err != nil {
		return err
	}
	l, err := server.Listen(cfg.Listen, cfg.Port)
	if err != nil {
		return err
	}
	h, err := server.New(cfg, web.Page())
	if err != nil {
		return err
	}
	return listenAndServe(l, h)
}

// serveStudent has all that the student does on the lab host in one process,
// which has the student's rights and no more.
func serveStudent(args []string) error {
	f := flag.NewFlagSet("student", flag.ExitOnError)
	name := f.String("user", "", "`account` to become when started by root: the student")
	port := f.Int("port", 7682, "port on loopback")
	_ = f.Parse(args) // it exits
	if err := account.Become(*name); err != nil {
		return err
	}
	l, err := server.Listen("127.0.0.1", *port)
	if err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "rodeo-player-")
	if err != nil {
		return err
	}
	mux := http.NewServeMux()
	mux.Handle(terminal.Path, terminal.Handler("ssh", dir))
	mux.Handle(files.Prefix+"/", files.Handler(files.New("ssh", dir)))
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { _, _ = io.WriteString(w, "ok\n") })
	return listenAndServe(l, mux)
}

func set(args []string) error {
	cfg, err := options("set", args, nil)
	if err != nil {
		return err
	}
	values := map[string]string{}
	if err := json.NewDecoder(os.Stdin).Decode(&values); err != nil {
		return fmt.Errorf("standard input must be a JSON object of texts: %w", err)
	}
	r, err := runner.New(cfg, cfg.StateDir)
	if err != nil {
		return err
	}
	return r.SetVariables(values)
}

// cleanup undoes what the track's setup made outside the lab, such as accounts.
func cleanup(args []string) error {
	cfg, err := options("cleanup", args, nil)
	if err != nil {
		return err
	}
	r, err := runner.New(cfg, cfg.StateDir)
	if err != nil {
		return err
	}
	done, err := r.Cleanup()
	if err != nil {
		return err
	}
	for _, s := range done { // not what they said: scripts print passwords
		fmt.Printf("cleanup-%s: %s\n", s.Machine, result(runner.Run{s}))
	}
	if !done.OK() {
		return errReported
	}
	return nil
}

// errReported is a failure that the output already told.
var errReported = errors.New("failed")

func test(args []string) error {
	var keepGoing bool
	var expectFile string
	cfg, err := options("test", args, func(f *flag.FlagSet) {
		f.BoolVar(&keepGoing, "keep-going", false, "do not stop at the first chapter that fails")
		f.StringVar(&expectFile, "expect", "", "YAML `file` with the result each check must have before its solve")
	})
	if err != nil {
		return err
	}
	var expect map[string]string
	if expectFile != "" {
		if expect, err = track.Expectations(expectFile); err != nil {
			return err
		}
	}
	// The student's progress stays as it is.
	r, err := runner.ForTest(cfg, filepath.Join(filepath.Dir(filepath.Clean(cfg.StateDir)), "test-state"))
	if err != nil {
		return err
	}
	ok, err := r.Test(expect, keepGoing, func(t *runner.ChapterTest) { report(os.Stdout, t) })
	if err == nil && !ok {
		err = errReported
	}
	return err
}

func result(run runner.Run) string {
	s := run.Failed()
	switch {
	case len(run) == 0:
		return "-"
	case s == nil:
		return "ok"
	case s.TimedOut:
		return "timeout"
	}
	return fmt.Sprintf("exit %d", s.Exit)
}

func report(w io.Writer, t *runner.ChapterTest) {
	line := fmt.Sprintf("%-45s setup %-8s check %-8s solve %-8s check %-8s cleanup %s\n", t.Chapter,
		result(t.Setup), result(t.FirstCheck), result(t.Solve), result(t.FinalCheck), result(t.Cleanup))
	if !t.FirstCheckOK() {
		line += fmt.Sprintf("    the check before the solve must %s: it gave %s\n", t.Expect, result(t.FirstCheck))
	}
	for _, s := range t.FinalCheck {
		if s.OK() {
			continue
		}
		output := strings.TrimSpace(s.Output)
		line += "    " + s.Machine + ": " + strings.ReplaceAll(output[max(0, len(output)-2000):], "\n", "\n    ") + "\n"
	}
	_, _ = io.WriteString(w, line)
}
