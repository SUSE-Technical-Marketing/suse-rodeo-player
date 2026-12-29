// Package machine reaches the lab's other machines with ssh. A machine needs
// nothing but its SSH server: whoever calls brings the commands along.
package machine

import (
	"regexp"
	"strings"
)

// No leading dash: the address becomes an argument of ssh.
var address = regexp.MustCompile(`^(?:[a-z_][a-z0-9_-]{0,31}@)?[A-Za-z0-9][A-Za-z0-9.-]{0,252}$`)

// Valid reports whether text is an address as ssh takes it: [user@]host.
func Valid(text string) bool { return address.MatchString(text) }

// SSH is the command line that runs command on the machine at address, with
// options for this use of it. It never asks anything: keys must do.
func SSH(program, address, command string, options ...string) []string {
	argv := []string{
		program, "-o", "BatchMode=yes", "-o", "ConnectTimeout=10", "-o", "StrictHostKeyChecking=accept-new",
		"-o", "ServerAliveInterval=15", "-o", "ServerAliveCountMax=4",
	}
	return append(append(argv, options...), address, command)
}

// Quote makes one command line for a shell of args.
func Quote(args ...string) string {
	quoted := make([]string, len(args))
	for i, a := range args {
		quoted[i] = "'" + strings.ReplaceAll(a, "'", `'"'"'`) + "'"
	}
	return strings.Join(quoted, " ")
}
