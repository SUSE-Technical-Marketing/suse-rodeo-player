package machine

import (
	"os"
	"strings"
)

// Locked reports whether this process may be locked down by systemd, with most of
// the host read-only: then root's work for a student goes through Outside.
func Locked() bool {
	_, err := os.Stat("/run/systemd/system")
	return err == nil && os.Geteuid() == 0
}

// Outside is the command line that has systemd run argv as root on this host, free
// of what this service is held to. systemd cannot be given a pipe of ours: SELinux
// keeps it from reading that.
func Outside(options []string, argv ...string) []string {
	run := append([]string{"systemd-run", "--quiet", "--collect"}, options...)
	run = append(run, "--")
	for _, a := range argv {
		run = append(run, strings.ReplaceAll(a, "$", "$$")) // it fills in variables
	}
	return run
}
