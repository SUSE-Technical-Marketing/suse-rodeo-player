// Package vars keeps the lab's variables: values that chapter scripts publish
// with `agent variable set KEY VALUE` and the guide shows.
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

// EnvFile tells a chapter script's `agent` where the variables are.
const EnvFile = "RODEO_PLAYER_VARS"

var key = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

// Read returns the variables in the file, none when there is no file yet.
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

// Set adds values to the file, which stays readable by its owner only. Scripts
// on several machines may do so at once.
func Set(path string, values map[string]string) error {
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
	maps.Copy(all, values)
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
// at path. It returns the exit code.
func Agent(path string, args []string, stdout, stderr io.Writer) int {
	fail := func(format string, a ...any) int {
		fmt.Fprintf(stderr, "agent: "+format+"\n", a...) //nolint:errcheck // nowhere to report it
		return 2
	}
	if path == "" {
		return fail("%s is not set (only chapter scripts get this agent)", EnvFile)
	}
	switch {
	case len(args) == 4 && args[0] == "variable" && args[1] == "set":
		if err := Set(path, map[string]string{args[2]: args[3]}); err != nil {
			return fail("%v", err)
		}
	case len(args) == 3 && args[0] == "variable" && args[1] == "get":
		values, err := Read(path)
		if err != nil {
			return fail("%v", err)
		}
		value, ok := values[args[2]]
		if !ok {
			return 1
		}
		fmt.Fprintln(stdout, value) //nolint:errcheck // nowhere to report it
	default:
		return fail("unsupported command %q\nusage: agent variable set KEY VALUE | agent variable get KEY", strings.Join(args, " "))
	}
	return 0
}
