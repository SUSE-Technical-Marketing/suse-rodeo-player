package track

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

// golden.json holds what the player's first, Python version made of the same
// input: a real track's chapters, and headings in all the languages it knows.
type golden struct {
	Values, URLs map[string]string
	Chapters     []struct {
		Dir, Slug, Title, Teaser, Difficulty string
		Tabs                                 []struct {
			Title, Type string
			Port        *int
		}
		Body    string
		Name    [2]any
		Outline json.RawMessage
	}
	Headings []struct {
		Title, Clean string
		First, Later [3]any
	}
	Outlines []struct {
		Markdown string
		Outline  json.RawMessage
	}
}

func readGolden(t *testing.T) (g golden) {
	t.Helper()
	raw, err := os.ReadFile("testdata/golden.json")
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(raw, &g); err != nil {
		t.Fatal(err)
	}
	return g
}

// same compares two values as the JSON a browser would get.
func same(t *testing.T, what string, got, want any) {
	t.Helper()
	normal := func(v any) (out any) {
		raw, err := json.Marshal(v)
		if err == nil {
			err = json.Unmarshal(raw, &out)
		}
		if err != nil {
			t.Fatal(err)
		}
		return out
	}
	if g, w := normal(got), normal(want); !reflect.DeepEqual(g, w) {
		t.Errorf("%s\n got %v\nwant %v", what, g, w)
	}
}

func TestARealTrackReadsAsBefore(t *testing.T) {
	g := readGolden(t)
	chapters, err := Load("testdata/suse-virt-rodeo", false)
	if err != nil {
		t.Fatal(err)
	}
	if len(chapters) != 8 || len(chapters) != len(g.Chapters) {
		t.Fatalf("%d chapters", len(chapters))
	}
	for i, want := range g.Chapters {
		c := chapters[i]
		same(t, c.Dir, []string{c.Dir, c.Slug, c.Title, c.Teaser, c.Difficulty}, []string{want.Dir, want.Slug, want.Title, want.Teaser, want.Difficulty})
		for j, tab := range want.Tabs {
			same(t, c.Dir+" tab", []any{c.Tabs[j].Title, c.Tabs[j].Type, c.Tabs[j].Port}, []any{tab.Title, tab.Type, tab.Port})
		}
		body := Render(c.Body, func(_, key string) (string, bool) { v, ok := g.Values[key]; return v, ok }, func(_, port string) string { return g.URLs[port] })
		if body != want.Body {
			t.Errorf("%s renders differently:\n%s\n--- want\n%s", c.Dir, body, want.Body)
		}
		number, name := ChapterName(c.Title)
		same(t, c.Dir+" name", []any{number, name}, want.Name)
		same(t, c.Dir+" outline", NewOutline(body), want.Outline)
	}
}

func TestHeadings(t *testing.T) {
	for _, h := range readGolden(t).Headings {
		if got := cleanTitle(h.Title); got != h.Clean {
			t.Errorf("cleanTitle(%q) = %q, want %q", h.Title, got, h.Clean)
		}
		for first, want := range map[bool][3]any{true: h.First, false: h.Later} {
			kind, number, name := classify(h.Title, first)
			same(t, h.Title, []any{kind, number, name}, want)
		}
	}
}

func TestOutlines(t *testing.T) {
	for _, o := range readGolden(t).Outlines {
		same(t, o.Markdown, NewOutline(o.Markdown), o.Outline)
	}
}

func TestVariablesAndButtons(t *testing.T) {
	url := func(hostname, port string) string {
		return map[string]string{"kvm-host:8443": "https://hv.example/", "vega:443": "https://vega.example/"}[hostname+":"+port]
	}
	const pw = `[[ Instruqt-Var key="PW" hostname="kvm-host" ]]`
	for name, c := range map[string]struct {
		body   string
		values map[string]string
		want   string
	}{
		"escaped":         {pw, map[string]string{"PW": "<b>&"}, `<code class="rodeo-var" title="Click to copy">&lt;b&gt;&amp;</code>`},
		"not set":         {pw, nil, `<span class="rodeo-var-missing">PW not set</span>`},
		"of its machine":  {pw, map[string]string{"PW": "own", "vega PW": "other"}, `<code class="rodeo-var" title="Click to copy">own</code>`},
		"of another one":  {`[[Instruqt-Var key="PW" hostname="vega"]]`, map[string]string{"PW": "own"}, `<span class="rodeo-var-missing">PW not set</span>`},
		"of no machine":   {`[[Instruqt-Var key="PW"]]`, map[string]string{" PW": "x"}, `<code class="rodeo-var" title="Click to copy">x</code>`},
		"inside a tag":    {`<a href="` + pw + `">x</a>`, map[string]string{"PW": `"x`}, `<a href="&quot;x">x</a>`},
		"no second round": {pw, map[string]string{"PW": pw}, `<code class="rodeo-var" title="Click to copy">[[ Instruqt-Var key=&quot;PW&quot; hostname=&quot;kvm-host&quot; ]]</code>`},
		"button": {`a [button label="<span id="x" no>UI</span> 1" variant="success"](tab-0) b`, nil,
			`a <button type="button" class="rodeo-tab-button" data-tab="0">UI 1</button> b`},
		"plain span stays": {`<span class="a">x<span lang="en">y</span></span>`, nil, `<span class="a">xy</span>`},
		"stray end tag":    {`x</span>`, nil, `x</span>`},
		"sandbox address":  {`(https://kvm-host.abc123.instruqt.io:8443/dash) https://h.x.instruqt.io`, nil, `(https://hv.example/dash) /`},
		"another machine":  {`https://vega.abc123.instruqt.io/x`, nil, `https://vega.example/x`},
	} {
		value := func(hostname, key string) (string, bool) {
			if hostname != "kvm-host" {
				key = hostname + " " + key
			}
			v, ok := c.values[key]
			return v, ok
		}
		if got := Render(c.body, value, url); got != c.want {
			t.Errorf("%s:\n got %s\nwant %s", name, got, c.want)
		}
	}
}

func write(t *testing.T, path, text string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(text), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestLoad(t *testing.T) {
	dir := t.TempDir()
	if _, err := Load(dir, false); err == nil {
		t.Error("a track without chapters loads")
	}
	if c, err := Load(dir, true); err != nil || len(c) != 0 {
		t.Error("a lab may have no chapters", c, err)
	}
	write(t, dir+"/02-b/assignment.md", "---\r\ntitle: 7\r\ntitle: Two\r\ntabs:\r\n- {title: A, port: \"80\"}\r\n---\r\n\r\nBody\r\n")
	write(t, dir+"/02-b/check-kvm-host", "")
	write(t, dir+"/02-b/setup-other", "")
	write(t, dir+"/01-a/assignment.md", "no front matter")
	write(t, dir+"/03-c/README.md", "not a chapter")
	write(t, dir+"/assets/assignment.md", "not a chapter")
	c, err := Load(dir, false)
	if err != nil || len(c) != 2 {
		t.Fatal(c, err)
	}
	if c[0].Title != "01-a" || c[0].Slug != "a" || c[0].Body != "no front matter" {
		t.Errorf("%+v", c[0])
	}
	if c[1].Title != "Two" || c[1].Body != "Body\n" || *c[1].Tabs[0].Port != 80 || !c[1].Has(Check) || c[1].Has(Solve) || c[1].Scripts[Setup][0].Machine != "other" {
		t.Errorf("%+v", c[1])
	}
	for _, bad := range []string{"---\ntitle: x\n", "---\ntitle: [\n---\n", "---\ntabs: [{port: x}]\n---\n"} {
		write(t, dir+"/01-a/assignment.md", bad)
		if _, err := Load(dir, false); err == nil || !strings.Contains(err.Error(), "01-a") {
			t.Errorf("%q gives %v", bad, err)
		}
	}
}

func TestExpectations(t *testing.T) {
	path := t.TempDir() + "/e.yaml"
	write(t, path, "first_check:\n  01-a: pass\n  02-b: fail\n")
	if e, err := Expectations(path); err != nil || e["01-a"] != "pass" || e["02-b"] != "fail" {
		t.Error(e, err)
	}
	write(t, path, "first_check:\n  01-a: maybe\n")
	if _, err := Expectations(path); err == nil {
		t.Error("an unknown result is accepted")
	}
}
