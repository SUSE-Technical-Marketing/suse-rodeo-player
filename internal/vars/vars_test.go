package vars

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"testing"
)

func TestAgent(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vars.json")
	for _, c := range []struct {
		args []string
		code int
		out  string
	}{
		{[]string{"variable", "set", "PW", "s3 <&> é"}, 0, ""},
		{[]string{"variable", "set", "B", "2"}, 0, ""},
		{[]string{"variable", "get", "PW"}, 0, "s3 <&> é\n"},
		{[]string{"variable", "get", "MISSING"}, 1, ""},
		{[]string{"variable", "set", "bad-key", "x"}, 2, ""},
		{[]string{"variable", "set", "A"}, 2, ""},
		{[]string{"checkpoint"}, 2, ""},
	} {
		var out, errs bytes.Buffer
		if code := Agent(path, c.args, &out, &errs); code != c.code || out.String() != c.out || (code == 2) != (errs.Len() > 0) {
			t.Errorf("%v: %d %q %q", c.args, code, out.String(), errs.String())
		}
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Error(info, err)
	}
	if left, _ := filepath.Glob(filepath.Join(filepath.Dir(path), ".tmp-*")); left != nil {
		t.Error("left behind", left)
	}
	if Agent("", []string{"variable", "get", "B"}, &bytes.Buffer{}, &bytes.Buffer{}) != 2 {
		t.Error("works outside a chapter's script")
	}
}

func TestSetFromSeveralSides(t *testing.T) {
	path := filepath.Join(t.TempDir(), "vars.json")
	var all sync.WaitGroup
	for i := range 50 {
		all.Go(func() {
			if err := Set(path, map[string]string{fmt.Sprint("V", i): "x"}); err != nil {
				t.Error(err)
			}
		})
	}
	all.Wait()
	if values, err := Read(path); err != nil || len(values) != 50 {
		t.Error(len(values), err)
	}
}
