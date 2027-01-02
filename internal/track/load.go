// Package track reads a rodeo track: its chapters, their tabs and scripts, and
// the text of each, ready for the page.
package track

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"

	"go.yaml.in/yaml/v3"
)

// Kind is one of a chapter's scripts.
type Kind string

// The scripts a chapter can have, as <kind>-<machine> beside its text.
const (
	Setup   Kind = "setup"
	Check   Kind = "check"
	Solve   Kind = "solve"
	Cleanup Kind = "cleanup"
)

var kinds = []Kind{Setup, Check, Solve, Cleanup}

// Chapter is one NN-slug folder of a track.
type Chapter struct {
	Index      int
	Dir        string // the folder's name
	Path       string // where it is
	Slug       string
	Title      string
	Teaser     string
	Difficulty string
	Language   string // of its texts, such as en
	Tabs       []Tab
	Body       string
	Scripts    map[Kind][]Script
}

// Script is one script of a chapter, for one machine.
type Script struct {
	Machine string // as its file name has it
	Path    string
}

// Has reports whether the chapter brings such a script, for any machine.
func (c *Chapter) Has(kind Kind) bool { return len(c.Scripts[kind]) > 0 }

var (
	chapterDir = regexp.MustCompile(`^\d+-[a-z0-9][a-z0-9-]*$`)
	fence      = regexp.MustCompile(`(?m)^---\s*$`)
	quotedLine = regexp.MustCompile(`^([A-Za-z_][\w-]*): "(.*)"\s*$`)
	unicodeEsc = regexp.MustCompile(`\\U[0-9a-fA-F]{8}|\\u[0-9a-fA-F]{4}`)
)

// Load returns the track's chapters in the order of their folder names. No
// chapters is an error unless allowEmpty.
func Load(dir string, allowEmpty bool) ([]Chapter, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var chapters []Chapter
	browsers := sync.OnceValues(func() (map[string]string, error) { return loadBrowsers(dir) })
	for _, e := range entries {
		path := filepath.Join(dir, e.Name())
		text := filepath.Join(path, "assignment.md")
		if !chapterDir.MatchString(e.Name()) || !isFile(text) {
			continue
		}
		c, err := loadChapter(text)
		if err == nil {
			err = c.findSites(browsers)
		}
		if err != nil {
			return nil, fmt.Errorf("%s: %w", text, err)
		}
		c.Index, c.Dir, c.Path = len(chapters), e.Name(), path
		if c.Slug == "" {
			_, c.Slug, _ = strings.Cut(e.Name(), "-")
		}
		if c.Title == "" {
			c.Title = e.Name()
		}
		if err := c.findScripts(); err != nil {
			return nil, err
		}
		chapters = append(chapters, *c)
	}
	if chapters == nil && !allowEmpty {
		return nil, fmt.Errorf("no NN-slug/assignment.md chapters under %s", dir)
	}
	return chapters, nil
}

// ScriptsDir is the folder with the scripts of the track as a whole.
const ScriptsDir = "track_scripts"

// LoadScripts returns the track's own setup and cleanup, as a chapter without
// text. A track may have none.
func LoadScripts(dir string) (*Chapter, error) {
	c := &Chapter{Index: -1, Dir: ScriptsDir, Path: filepath.Join(dir, ScriptsDir), Scripts: map[Kind][]Script{}}
	if _, err := os.Stat(c.Path); errors.Is(err, fs.ErrNotExist) {
		return c, nil
	}
	return c, c.findScripts()
}

// findScripts takes every file named like a script. Whether its machine exists
// is for the caller to say: skipping one here would make its check a pass.
func (c *Chapter) findScripts() error {
	beside, err := os.ReadDir(c.Path)
	if err != nil {
		return err
	}
	for _, f := range beside {
		kind, machine, ok := strings.Cut(f.Name(), "-")
		script := filepath.Join(c.Path, f.Name())
		if k := Kind(kind); ok && slices.Contains(kinds, k) && isFile(script) {
			c.Scripts[k] = append(c.Scripts[k], Script{machine, script})
		}
	}
	return nil
}

func isFile(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular()
}

func loadChapter(path string) (*Chapter, error) {
	raw, err := os.ReadFile(path) //nolint:gosec // a chapter of the configured track
	if err != nil {
		return nil, err
	}
	meta, body, err := split(strings.NewReplacer("\r\n", "\n", "\r", "\n").Replace(string(raw)))
	if err != nil {
		return nil, err
	}
	c := &Chapter{
		Slug: meta.text("slug"), Title: meta.text("title"), Teaser: meta.text("teaser"),
		Difficulty: meta.text("difficulty"), Language: Original, Body: body, Scripts: map[Kind][]Script{},
	}
	for _, t := range meta.list("tabs") {
		tab := Tab{Title: t.text("title"), Type: t.text("type"), Hostname: t.text("hostname"), Path: t.text("path"), URL: t.text("url"), NewWindow: t.text("new_window") == "true",
			Cmd: t.text("cmd")}
		if port := t.text("port"); port != "" {
			n, err := strconv.Atoi(port)
			if err != nil {
				return nil, fmt.Errorf("tab %q: port %q is not a number", tab.Title, port)
			}
			tab.Port = &n
		}
		c.Tabs = append(c.Tabs, tab)
	}
	return c, nil
}

// split separates the front matter from the chapter's text.
func split(text string) (mapping, string, error) {
	if !strings.HasPrefix(text, "---") {
		return mapping{}, text, nil
	}
	parts := fence.Split(text, 3)
	if len(parts) < 3 {
		return mapping{}, "", errors.New("the front matter has no end")
	}
	var doc yaml.Node
	if err := yaml.Unmarshal([]byte(parts[1]), &doc); err != nil {
		if yaml.Unmarshal([]byte(repair(parts[1])), &doc) != nil {
			return mapping{}, "", err
		}
	}
	meta := mapping{}
	if len(doc.Content) > 0 {
		meta.node = doc.Content[0]
	}
	return meta, strings.TrimLeft(parts[2], "\n"), nil
}

// repair makes front matter from rmstory loadable. It writes
//
//	title: "<span id="assignment.7" ...>...</span>"
//
// with bare double quotes inside double quotes, which is not YAML. Such lines
// get single quotes, and the escapes that double quotes would have decoded.
func repair(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		m := quotedLine.FindStringSubmatch(line)
		if m == nil || !strings.Contains(m[2], `"`) {
			continue
		}
		inner := unicodeEsc.ReplaceAllStringFunc(m[2], func(esc string) string {
			n, _ := strconv.ParseUint(esc[2:], 16, 32) // the pattern allows nothing else
			return string(rune(n))                     //nolint:gosec // an impossible one becomes U+FFFD
		})
		lines[i] = m[1] + ": '" + strings.ReplaceAll(inner, "'", "''") + "'"
	}
	return strings.Join(lines, "\n")
}

// mapping reads a YAML mapping loosely: authors write a port with or without
// quotes, repeat a key, or leave one empty, and the track still loads.
type mapping struct{ node *yaml.Node }

func (m mapping) get(key string) *yaml.Node {
	if m.node == nil || m.node.Kind != yaml.MappingNode {
		return nil
	}
	for i := len(m.node.Content) - 2; i >= 0; i -= 2 { // the last one wins
		if m.node.Content[i].Value == key {
			return resolve(m.node.Content[i+1])
		}
	}
	return nil
}

func resolve(n *yaml.Node) *yaml.Node {
	if n.Kind == yaml.AliasNode {
		return n.Alias
	}
	return n
}

func (m mapping) text(key string) string {
	n := m.get(key)
	if n == nil || n.Kind != yaml.ScalarNode || n.Tag == "!!null" {
		return ""
	}
	return n.Value
}

func (m mapping) list(key string) []mapping {
	n := m.get(key)
	if n == nil || n.Kind != yaml.SequenceNode {
		return nil
	}
	out := make([]mapping, 0, len(n.Content))
	for _, item := range n.Content {
		out = append(out, mapping{resolve(item)})
	}
	return out
}

// Expectations reads what each chapter's check must do before its solve:
// "pass", "fail" or "any", by folder name.
func Expectations(path string) (map[string]string, error) {
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	var file struct {
		FirstCheck map[string]string `yaml:"first_check"`
	}
	if err := yaml.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	for chapter, want := range file.FirstCheck {
		if want != "pass" && want != "fail" && want != "any" {
			return nil, fmt.Errorf("%s: first_check must be pass, fail or any, not %q", chapter, want)
		}
	}
	return file.FirstCheck, nil
}
