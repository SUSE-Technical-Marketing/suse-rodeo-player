// Package files serves the editor tabs: list a folder, read a file, save it.
//
// It runs in the player, for editor tabs that are root's, or under the student's
// account in one service with the terminal. Either way the editor opens exactly what
// the terminals can, and nothing here needs to guard more than that. Keeping paths
// under the tab's folder is tidiness, not a security boundary.
//
// Every operation is a small shell script. On this host it runs directly, or
// outside a service that is locked down. On another machine it goes through ssh with
// the key of whoever this runs as, so a machine needs nothing but a shell, GNU find
// and coreutils.
//
// A save names the version (SHA-256) it started from. When the file changed
// since, the save is refused and the page asks the student.
package files

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/machine"
)

// Limits.
const (
	maxFile    = 1 << 20
	maxEntries = 2000
	timeout    = 20 * time.Second
)

// Error is a refusal, with the HTTP status that says so. Never 502, 503 or 504:
// from those the page concludes that the lab itself is away.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return e.Message }

var failures = map[int]*Error{
	40: {http.StatusNotFound, "it is not there"},
	41: {http.StatusForbidden, "the lab account may not open it"},
	42: {http.StatusBadRequest, "it is not the right kind of file"},
	43: {http.StatusRequestEntityTooLarge, "it is too large to edit here"},
	44: {http.StatusConflict, "it changed on the machine"},
	45: {http.StatusInsufficientStorage, "the machine could not store it"},
}

const (
	findPath = `
case $1 in "~") p=$HOME;; "~/"*) p=$HOME/${1#??};; *) p=$1;; esac
p=$p/$2
e=$(LC_ALL=C stat -L -- "$p" 2>&1 >/dev/null) || case $e in *denied*) exit 41;; *) exit 40;; esac
`
	findFile = findPath + `
[ -f "$p" ] || exit 42
[ -r "$p" ] || exit 41
`
	readScript = findFile + `
[ "$(stat -Lc %s -- "$p")" -le "$3" ] || exit 43
if [ -w "$p" ]; then echo w; else echo r; fi
cat -- "$p"
`
	listScript = findPath + `
[ -d "$p" ] || exit 42
cd -- "$p" 2>/dev/null && [ -r . ] || exit 41
find -L . -mindepth 1 -maxdepth 1 -printf '%y\t%f\0' 2>/dev/null | head -z -n "$3"
`
	// The upload is checked before it touches the file, so a broken connection
	// cannot leave half of one. Writing into the file itself, not over it with a
	// rename, keeps its owner, mode and links.
	writeScript = findFile + `
[ -w "$p" ] || exit 41
t=$(mktemp) || exit 45
trap 'rm -f "$t"' EXIT
cat > "$t"
sum() { sha256sum < "$1" | cut -c1-64; }
[ "$(sum "$t")" = "$4" ] || exit 45
now=$(sum "$p")
[ "$now" != "$4" ] || exit 0
[ "$now" = "$3" ] || exit 44
cat "$t" > "$p" || exit 45
`
)

var (
	rootPath    = regexp.MustCompile(`^(/|~(/|$))`)
	versionText = regexp.MustCompile(`^[0-9a-f]{64}$`)
)

// Folder is what one editor tab shows: a machine's address ("" = this host) and a
// path there.
type Folder struct{ machine, root string }

// NewFolder checks both names.
func NewFolder(address, root string) (Folder, error) {
	if address != "" && !machine.Valid(address) {
		return Folder{}, &Error{http.StatusBadRequest, "bad machine name"}
	}
	if !rootPath.MatchString(root) || strings.ContainsRune(root, 0) {
		return Folder{}, &Error{http.StatusBadRequest, "the folder must start with / or ~"}
	}
	return Folder{address, root}, nil
}

// Query names the folder in a request to this service.
func (f Folder) Query() string {
	return url.Values{"machine": {f.machine}, "root": {f.root}}.Encode()
}

// Entry is a file or folder in a Listing.
type Entry struct {
	Name string `json:"name"`
	Dir  bool   `json:"dir"`
}

// Listing is a folder's contents, folders first.
type Listing struct {
	Entries   []Entry `json:"entries"`
	Truncated bool    `json:"truncated"`
}

// Text is a file as the editor shows it.
type Text struct {
	Text     string `json:"text"`
	Version  string `json:"version"`
	Writable bool   `json:"writable"`
}

// Files does the work.
type Files struct {
	ssh     string
	sockets string // connections are kept a while: a new one per save would be slow
	home    string // on this host, for root; "" = this process's own
	work    string // where root's work on this host leaves its input and output
}

// New returns a Files that reaches other machines with the ssh command given,
// and keeps its connections in the folder sockets.
func New(ssh, sockets string) *Files { return &Files{ssh: ssh, sockets: sockets} }

// AsRoot is New for root: on this host, whose root lives in home, nothing is
// read-only for it. work is a folder that only root can open.
func AsRoot(ssh, sockets, home, work string) *Files { return &Files{ssh, sockets, home, work} }

// outside runs its arguments with a folder's files as input and output.
const outside = `d=$1; shift; exec < "$d/in" > "$d/out" && exec "$@"`

// escape runs argv on this host outside the lockdown of this service.
func (f *Files) escape(ctx context.Context, argv []string, data []byte) ([]byte, error) {
	if err := os.MkdirAll(f.work, 0o700); err != nil {
		return nil, err
	}
	dir, err := os.MkdirTemp(f.work, "file-")
	if err != nil {
		return nil, err
	}
	defer os.RemoveAll(dir) //nolint:errcheck // root's own folder
	if err := os.WriteFile(dir+"/in", data, 0o600); err != nil {
		return nil, err
	}
	argv = machine.Outside([]string{"--wait", "--setenv=HOME=" + f.home, fmt.Sprintf("--property=RuntimeMaxSec=%.0f", timeout.Seconds())},
		append([]string{"sh", "-c", outside, "sh", dir}, argv...)...)
	if _, err := exec.CommandContext(ctx, argv[0], argv[1:]...).Output(); err != nil { //nolint:gosec // our own scripts
		return nil, err
	}
	return os.ReadFile(dir + "/out") //nolint:gosec // written just now
}

func direct(ctx context.Context, argv []string, data []byte) ([]byte, error) {
	cmd := exec.CommandContext(ctx, argv[0], argv[1:]...) //nolint:gosec // our own scripts; see machine.Valid
	cmd.WaitDelay = time.Second
	cmd.Stdin = bytes.NewReader(data)
	return cmd.Output()
}

func (f *Files) run(ctx context.Context, folder Folder, path, script string, data []byte, args ...string) ([]byte, error) {
	if strings.HasPrefix(path, "/") || strings.ContainsRune(path, 0) || slices.Contains(strings.Split(path, "/"), "..") {
		return nil, &Error{http.StatusBadRequest, "bad path"}
	}
	argv := append([]string{"sh", "-c", script, "sh", folder.root, path}, args...)
	run := direct
	switch {
	case folder.machine == "" && f.home != "" && machine.Locked():
		run = f.escape
	case folder.machine == "" && f.home != "":
		argv = append([]string{"env", "HOME=" + f.home}, argv...)
	case folder.machine != "":
		argv = machine.SSH(f.ssh, folder.machine, machine.Quote(argv...), "-T",
			"-o", "ControlMaster=auto", "-o", "ControlPath="+f.sockets+"/%C", "-o", "ControlPersist=120")
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	out, err := run(ctx, argv, data)
	var exit *exec.ExitError
	switch {
	case err == nil:
		return out, nil
	case ctx.Err() != nil:
		return nil, &Error{http.StatusInternalServerError, "the machine did not answer in time"}
	case !errors.As(err, &exit):
		return nil, &Error{http.StatusInternalServerError, "cannot run " + argv[0]}
	case exit.ExitCode() == 255 && folder.machine != "":
		return nil, &Error{http.StatusInternalServerError, "cannot log in to " + folder.machine}
	case failures[exit.ExitCode()] != nil:
		return nil, failures[exit.ExitCode()]
	}
	return nil, &Error{http.StatusInternalServerError, "the machine reported an error"}
}

// List shows a folder below the tab's.
func (f *Files) List(ctx context.Context, folder Folder, path string) (*Listing, error) {
	out, err := f.run(ctx, folder, path, listScript, nil, fmt.Sprint(maxEntries+1))
	if err != nil {
		return nil, err
	}
	lines := strings.Split(string(out), "\x00")
	lines = lines[:len(lines)-1]
	l := &Listing{Entries: []Entry{}, Truncated: len(lines) > maxEntries}
	for _, line := range lines[:min(len(lines), maxEntries)] {
		kind, name, _ := strings.Cut(line, "\t")
		if (kind == "d" || kind == "f") && utf8.ValidString(name) { // no way to name others in a URL
			l.Entries = append(l.Entries, Entry{name, kind == "d"})
		}
	}
	slices.SortFunc(l.Entries, func(a, b Entry) int {
		if a.Dir != b.Dir {
			if a.Dir {
				return -1
			}
			return 1
		}
		return cmp.Or(cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.Name, b.Name))
	})
	return l, nil
}

func version(data []byte) string { return fmt.Sprintf("%x", sha256.Sum256(data)) }

// Read opens a text file.
func (f *Files) Read(ctx context.Context, folder Folder, path string) (*Text, error) {
	out, err := f.run(ctx, folder, path, readScript, nil, fmt.Sprint(maxFile))
	if err != nil {
		return nil, err
	}
	flag, data, _ := bytes.Cut(out, []byte("\n"))
	if !utf8.Valid(data) || bytes.IndexByte(data, 0) >= 0 {
		return nil, &Error{http.StatusUnsupportedMediaType, "it is not a text file"}
	}
	return &Text{string(data), version(data), string(flag) == "w"}, nil
}

// Write saves text over the version given, and returns the new version.
func (f *Files) Write(ctx context.Context, folder Folder, path, text, from string) (string, error) {
	if !versionText.MatchString(from) {
		return "", &Error{http.StatusBadRequest, "bad version"}
	}
	if len(text) > maxFile {
		return "", failures[43]
	}
	to := version([]byte(text))
	_, err := f.run(ctx, folder, path, writeScript, []byte(text), from, to)
	return to, err
}
