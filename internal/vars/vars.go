// Package vars keeps the lab's variables: values that chapter scripts publish
// with `agent variable set KEY VALUE` and the guide shows.
//
// A variable belongs to the machine that set it, as on Instruqt: the guide asks
// for [[ Instruqt-Var key="KEY" hostname="MACHINE" ]]. No machine sees what
// another set. The file has them as "MACHINE/KEY", and as "KEY" those that the
// installer gave the whole lab.
package vars

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
)

// What a script's `agent` needs to know: where the variables are, and which
// machine it speaks for.
const (
	EnvFile    = "RODEO_PLAYER_VARS"
	EnvMachine = "RODEO_PLAYER_MACHINE"
)

var key = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Get returns a machine's variable: its own, or else the whole lab's.
func Get(all map[string]string, machine, key string) (value string, set bool) {
	if value, set = all[machine+"/"+key]; !set {
		value, set = all[key]
	}
	return value, set
}

// Read returns what is in the file, for Get. There may be no file yet.
func Read(path string) (map[string]string, error) {
	raw, err := os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	values := map[string]string{}
	if err := json.Unmarshal(raw, &values); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return values, nil
}

// Set adds a machine's values to the file, which stays readable by its owner
// only. Scripts on several machines may do so at once. Without a machine the
// values are for all of them, in place of what each had.
func Set(path, machine string, values map[string]string) error {
	for k := range values {
		if !key.MatchString(k) {
			return fmt.Errorf("invalid variable name %q", k)
		}
	}
	lock, err := os.OpenFile(filepath.Clean(path)+".lock", os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer lock.Close() //nolint:errcheck // this unlocks it
	if err := syscall.Flock(int(lock.Fd()), syscall.LOCK_EX); err != nil {
		return err
	}
	all, err := Read(path)
	if err != nil {
		return err
	}
	for k, v := range values {
		if machine == "" {
			maps.DeleteFunc(all, func(old, _ string) bool { return strings.HasSuffix(old, "/"+k) })
			all[k] = v
		} else {
			all[machine+"/"+k] = v
		}
	}
	raw, err := json.MarshalIndent(all, "", " ")
	if err != nil {
		return err
	}
	return WriteFile(path, raw)
}

// WriteFile replaces the file in one step, so a crash never leaves half of it.
// Only its owner can read it.
func WriteFile(path string, data []byte) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), ".tmp-*") // mode 0600
	if err != nil {
		return err
	}
	_, err = tmp.Write(data)
	err = errors.Join(err, tmp.Close())
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		_ = os.Remove(tmp.Name())
	}
	return err
}

// Agent is the `agent` command of chapter scripts, for the variables in the file
// at path, on that machine. A variable that no script set can still be in the
// environment of the script that asks; environment looks there. It returns the exit code.
func Agent(path, machine string, environment func(string) (string, bool), args []string, stdout, stderr io.Writer) int {
	fail := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "agent: "+format+"\n", a...) //nolint:errcheck // nowhere to report it
		return 2
	}
	if path == "" {
		return fail("%s is not set (only chapter scripts get this agent)", EnvFile)
	}
	switch {
	case len(args) == 4 && args[0] == "variable" && args[1] == "set":
		if err := Set(path, machine, map[string]string{args[2]: args[3]}); err != nil {
			return fail("%v", err)
		}
	case len(args) == 3 && args[0] == "variable" && args[1] == "get":
		values, err := Read(path)
		if err != nil {
			return fail("%v", err)
		}
		value, ok := Get(values, machine, args[2])
		if !ok {
			value, ok = environment(args[2])
		}
		if !ok {
			return 1
		}
		fmt.Fprintln(stdout, value) //nolint:errcheck // nowhere to report it
	default:
		return fail("unsupported command %q\nusage: agent variable set KEY VALUE | agent variable get KEY", strings.Join(args, " "))
	}
	return 0
}
