package terminal

import (
	"os"
	"os/exec"
	"strings"
	"testing"
)

// What a root terminal starts, on this computer and with nobody's rights.
func TestLogin(t *testing.T) {
	home := t.TempDir()
	// A su that says how it was called.
	if err := os.WriteFile(home+"/su", []byte("#!/bin/bash\necho \"su $*\" \"${INPUTRC##*/}\"\n"), 0o700); err != nil { //nolint:gosec // it is run
		t.Fatal(err)
	}
	if err := os.WriteFile(home+"/.bash_profile", []byte("PATH=$HOME:$PATH\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for cmd, want := range map[string]string{
		"":                    "shell\n",
		"echo \"a  b\" | cat": "a  b\n",
		"su - student":        "su -w INPUTRC - student inputrc\n",
		"su student":          "su student inputrc\n",
	} {
		args := loginArgs(&Root{Cmd: cmd})
		c := exec.Command(args[0], args[1:]...) //nolint:gosec // the above
		c.Env, c.Stdin = append(os.Environ(), "HOME="+home, "SHELL=/bin/bash", "XDG_CACHE_HOME="), strings.NewReader("echo shell\n")
		if out, err := c.Output(); err != nil || string(out) != want {
			t.Errorf("%q: %q %v, want %q", cmd, out, err, want)
		}
	}
}
