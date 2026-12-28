package files

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"syscall"
	"testing"
)

type lab struct {
	*Files
	folder Folder
	root   string
}

// onBoth runs a test on this host, and through an ssh that hands its last
// argument to a shell, as sshd does.
func onBoth(t *testing.T, test func(t *testing.T, l lab)) {
	for _, machine := range []string{"", "web1"} {
		t.Run("machine="+machine, func(t *testing.T) {
			dir := t.TempDir()
			root := dir + "/the lab's $HOME; dir"
			write(t, dir+"/ssh", "#!/bin/sh\nfor last; do :; done\nexec sh -c \"$last\"\n")
			if err := os.Mkdir(root, 0o755); err != nil {
				t.Fatal(err)
			}
			test(t, lab{New(dir+"/ssh", dir), folder(t, machine, root), root})
		})
	}
}

func folder(t *testing.T, machine, root string) Folder {
	t.Helper()
	f, err := NewFolder(machine, root)
	if err != nil {
		t.Fatal(err)
	}
	return f
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
}

func content(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func wantStatus(t *testing.T, status int, err error) {
	t.Helper()
	var refusal *Error
	if !errors.As(err, &refusal) || refusal.Status != status {
		t.Errorf("got %v, want status %d", err, status)
	}
}

func must[T any](t *testing.T) func(T, error) T {
	return func(v T, err error) T {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return v
	}
}

func TestList(t *testing.T) {
	onBoth(t, func(t *testing.T, l lab) {
		err := errors.Join(
			os.Mkdir(l.root+"/b dir", 0o755), os.WriteFile(l.root+"/a\nfile", nil, 0o644), os.WriteFile(l.root+"/.hidden", nil, 0o644),
			os.Symlink(l.root+"/b dir", l.root+"/to-dir"), os.Symlink(l.root+"/nowhere", l.root+"/broken"),
			syscall.Mkfifo(l.root+"/pipe", 0o644), os.WriteFile(l.root+"/not\xffutf8", nil, 0o644),
		)
		if err != nil {
			t.Fatal(err)
		}
		got := must[*Listing](t)(l.List(context.Background(), l.folder, ""))
		if want := (&Listing{Entries: []Entry{{"b dir", true}, {"to-dir", true}, {".hidden", false}, {"a\nfile", false}}}); !reflect.DeepEqual(got, want) {
			t.Errorf("%+v", got)
		}
		if got := must[*Listing](t)(l.List(context.Background(), l.folder, "b dir")); got.Entries == nil || len(got.Entries) != 0 {
			t.Errorf("%+v", got)
		}
		for i := range maxEntries {
			write(t, fmt.Sprintf("%s/%05d", l.root, i), "")
		}
		if got := must[*Listing](t)(l.List(context.Background(), l.folder, "")); !got.Truncated || len(got.Entries) > maxEntries {
			t.Error("a long folder is not cut", len(got.Entries))
		}
	})
}

func TestAFileComesBackAsItWasSaved(t *testing.T) {
	onBoth(t, func(t *testing.T, l lab) {
		path := l.root + "/it's a file"
		write(t, path, "old")
		if err := os.Chmod(path, 0o640); err != nil {
			t.Fatal(err)
		}
		before, _ := os.Stat(path)
		for _, text := range []string{"", "a: 1\n", "no newline", "dos\r\nlines\r\n", "é 🚀 $HOME `x` '\"\n", "\ufeffbom\n", "real \uFFFD"} {
			old := must[*Text](t)(l.Read(context.Background(), l.folder, "it's a file"))
			saved := must[string](t)(l.Write(context.Background(), l.folder, "it's a file", text, old.Version))
			got := must[*Text](t)(l.Read(context.Background(), l.folder, "it's a file"))
			if want := (&Text{text, saved, true}); !reflect.DeepEqual(got, want) || content(t, path) != text {
				t.Errorf("%q came back as %+v", text, got)
			}
		}
		if after, _ := os.Stat(path); !os.SameFile(before, after) || before.Mode() != after.Mode() {
			t.Error("it is another file now")
		}
	})
}

func TestAFileChangedMeanwhileIsNotOverwritten(t *testing.T) {
	onBoth(t, func(t *testing.T, l lab) {
		write(t, l.root+"/x", "one")
		v := must[*Text](t)(l.Read(context.Background(), l.folder, "x")).Version
		write(t, l.root+"/x", "from the terminal")
		_, err := l.Write(context.Background(), l.folder, "x", "from the editor", v)
		wantStatus(t, 409, err)
		if content(t, l.root+"/x") != "from the terminal" {
			t.Error("overwritten")
		}
		// The same text again is no conflict: a save whose answer got lost is repeated.
		must[string](t)(l.Write(context.Background(), l.folder, "x", "from the terminal", v))
	})
}

func TestWhatCannotBeEditedSaysWhy(t *testing.T) {
	onBoth(t, func(t *testing.T, l lab) {
		big, none := strings.Repeat("x", maxFile+1), strings.Repeat("0", 64)
		write(t, l.root+"/bin", "\x7fELF\x00")
		write(t, l.root+"/latin1", "\xe9")
		write(t, l.root+"/big", big)
		write(t, l.root+"/ro", "x")
		if err := errors.Join(os.Chmod(l.root+"/ro", 0o400), os.Mkdir(l.root+"/d", 0o755), os.Mkdir(l.root+"/locked", 0)); err != nil {
			t.Fatal(err)
		}
		reads := map[string]int{"bin": 415, "latin1": 415, "big": 413, "gone": 404, "d": 400}
		lists := map[string]int{"ro": 400, "gone": 404}
		for _, bad := range []string{"../x", "a/../../x", "/etc/passwd", "a\x00b"} {
			reads[bad], lists[bad] = 400, 400
			_, err := l.Write(context.Background(), l.folder, bad, "", none)
			wantStatus(t, 400, err)
		}
		if os.Geteuid() != 0 {
			reads["locked/x"], lists["locked"] = 403, 403
			ro := must[*Text](t)(l.Read(context.Background(), l.folder, "ro"))
			_, err := l.Write(context.Background(), l.folder, "ro", "y", ro.Version)
			if wantStatus(t, 403, err); ro.Writable {
				t.Error("ro is writable")
			}
		}
		for path, status := range reads {
			_, err := l.Read(context.Background(), l.folder, path)
			wantStatus(t, status, err)
		}
		for path, status := range lists {
			_, err := l.List(context.Background(), l.folder, path)
			wantStatus(t, status, err)
		}
		_, err := l.Write(context.Background(), l.folder, "x", big, none)
		wantStatus(t, 413, err)
		_, err = l.Write(context.Background(), l.folder, "ro", "", "not a version")
		wantStatus(t, 400, err)
	})
}

func TestFolders(t *testing.T) {
	for _, bad := range [][2]string{{"-oProxyCommand=x", "/"}, {"a b", "/"}, {"a;b", "/"}, {"root@-x", "/"}, {"a\n", "/"}, {"", "relative"}, {"", "~root"}, {"", "/a\x00"}} {
		_, err := NewFolder(bad[0], bad[1])
		wantStatus(t, 400, err)
	}
	if got := folder(t, "sles@192.168.122.9", "~/app").Query(); got != "machine=sles%40192.168.122.9&root=~%2Fapp" {
		t.Error(got)
	}
	home := t.TempDir()
	t.Setenv("HOME", home)
	if err := os.Mkdir(home+"/app", 0o755); err != nil {
		t.Fatal(err)
	}
	write(t, home+"/app/x", "hi")
	f := New("ssh", home)
	if got := must[*Text](t)(f.Read(context.Background(), folder(t, "", "~/app"), "x")); got.Text != "hi" {
		t.Error(got)
	}
	if got := must[*Listing](t)(f.List(context.Background(), folder(t, "", "~"), "")); len(got.Entries) != 1 {
		t.Error(got)
	}
}

func TestAMachineThatRefusesTheLoginIsNamed(t *testing.T) {
	ssh := filepath.Join(t.TempDir(), "ssh")
	write(t, ssh, "#!/bin/sh\nexit 255\n")
	_, err := New(ssh, "/tmp").List(context.Background(), folder(t, "web1", "/"), "")
	if wantStatus(t, 500, err); !strings.Contains(err.Error(), "web1") {
		t.Error(err)
	}
	_, err = New("/nowhere/ssh", "/tmp").List(context.Background(), folder(t, "web1", "/"), "")
	wantStatus(t, 500, err)
}

func TestNeverRoot(t *testing.T) {
	if err := Become("root"); !errors.Is(err, errRoot) {
		t.Error(err)
	}
	if err := Become("nobody-has-this-name"); err == nil {
		t.Error("an unknown account is accepted")
	}
}

func TestHTTP(t *testing.T) {
	dir := t.TempDir()
	write(t, dir+"/x", "one")
	s := httptest.NewServer(Handler(New("ssh", dir)))
	defer s.Close()
	query := "?" + folder(t, "", dir).Query() + "&path="
	call := func(method, path, header, body string) (int, map[string]any) {
		req, _ := http.NewRequest(method, s.URL+Prefix+path, strings.NewReader(body))
		req.Header.Set("X-Rodeo-Player", header)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		raw, _ := io.ReadAll(res.Body)
		var data map[string]any
		if err := json.Unmarshal(raw, &data); err != nil {
			t.Fatalf("%s: %v", raw, err)
		}
		return res.StatusCode, data
	}
	_, x := call("GET", "/file"+query+"x", "1", "")
	version := fmt.Sprint(x["version"])
	for _, c := range []struct {
		method, path, header, body string
		status                     int
	}{
		{"GET", "/healthz", "", "", 200},
		{"GET", "/list" + query, "", "", 403},
		{"GET", "/file" + query + "x", "", "", 403},
		{"PUT", "/file" + query + "x", "", "", 403},
		{"GET", "/list" + query, "1", "", 200},
		{"POST", "/file" + query + "x", "1", "", 404},
		{"GET", "/nothing" + query, "1", "", 404},
		{"GET", "/list?machine=-x&root=/", "1", "", 400},
		{"PUT", "/file" + query + "x", "1", "", 400},
		{"PUT", "/file" + query + "x", "1", "[]", 400},
		{"PUT", "/file" + query + "x", "1", `{"text": "x"}`, 400},
		{"PUT", "/file" + query + "x", "1", `{"text": 1, "version": "x"}`, 400},
		{"PUT", "/file" + query + "x", "1", `{"text": "\ud800", "version": "` + version + `"}`, 400},
		{"PUT", "/file" + query + "x", "1", `{"text": "` + strings.Repeat("x", maxBody) + `"}`, 413},
		{"PUT", "/file" + query + "x", "1", `{"text": "two \ufffd", "version": "` + version + `"}`, 200},
	} {
		if status, data := call(c.method, c.path, c.header, c.body); status != c.status {
			t.Errorf("%s %s %.60s: %d %v", c.method, c.path, c.body, status, data)
		}
	}
	if got := content(t, dir+"/x"); got != "two \uFFFD" {
		t.Errorf("%q", got)
	}
}
