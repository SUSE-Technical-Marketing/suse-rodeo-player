package track

import (
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"go.yaml.in/yaml/v3"
)

// Tab is one tab a chapter asks for.
type Tab struct {
	Title string
	Type  string // "service", "terminal", "code", "website" or "browser"
	// Hostname and Port say whose page a tab shows. A website or browser tab has
	// them when its address is one of Instruqt's, which every lab has elsewhere:
	// for https://rancher.manager.<sandbox>.instruqt.io that is rancher.manager, 443.
	Hostname  string
	Port      *int
	Path      string
	URL       string // of any other site
	NewWindow bool   // the site does not work inside the page
	// Cmd is what a terminal starts instead of root's shell, such as "su - student".
	Cmd string
}

// Machine is the name of the machine the tab is about.
func (t *Tab) Machine() string { return t.Hostname[strings.LastIndexByte(t.Hostname, '.')+1:] }

// sandboxSite is an address of Instruqt's. The sandbox's domain in it is written out, or
// ${_SANDBOX_DNS}, for which some labs have another: ${_SANDBOX_DNS:-${_SANDBOX_ID}.instruqt.io}.
var sandboxSite = regexp.MustCompile(`^(https?)://([A-Za-z0-9.-]+)\.` +
	`(?:(?:\$\{_SANDBOX_ID\}|\$_SANDBOX_ID|[A-Za-z0-9-]+)\.instruqt\.io|\$_SANDBOX_DNS|\$\{_SANDBOX_DNS(?::?-(?:\$\{\w+\}|[^{}])*)?\})` +
	`(?::(\d{1,5}))?(/.*)?$`)

// site makes the tab show the page at address.
func (t *Tab) site(address string) error {
	t.Hostname, t.Port, t.Path, t.URL = "", nil, "", ""
	if m := sandboxSite.FindStringSubmatch(address); m != nil {
		port := map[string]int{"http": 80, "https": 443}[m[1]]
		if m[3] != "" {
			port, _ = strconv.Atoi(m[3]) // the pattern allows nothing else
		}
		t.Hostname, t.Port, t.Path = m[2], &port, m[4]
		return nil
	}
	u, err := url.Parse(address)
	if err != nil || u.Host == "" || u.Scheme != "https" && u.Scheme != "http" {
		return fmt.Errorf("%q is no address of a website", address)
	}
	t.URL = address
	// Browsers show no http page inside an https one.
	t.NewWindow = t.NewWindow || u.Scheme == "http"
	return nil
}

// findSites gives the website and browser tabs their pages.
func (c *Chapter) findSites(browsers func() (map[string]string, error)) error {
	for i := range c.Tabs {
		t := &c.Tabs[i]
		address := t.URL
		switch t.Type {
		case "website":
		case "browser":
			known, err := browsers()
			if err != nil {
				return err
			}
			if address = known[t.Hostname]; address == "" {
				return fmt.Errorf("tab %q: no %q under virtualbrowsers in the track's config.yml", t.Title, t.Hostname)
			}
		default:
			continue
		}
		if err := t.site(address); err != nil {
			return fmt.Errorf("tab %q: %w", t.Title, err)
		}
	}
	return nil
}

// loadBrowsers reads the addresses of the browser tabs, by name, from the
// track's config.yml. The rest of that file describes Instruqt's machines.
func loadBrowsers(dir string) (map[string]string, error) {
	path := filepath.Join(dir, "config.yml")
	raw, err := os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return map[string]string{}, nil
	}
	if err != nil {
		return nil, err
	}
	var file struct {
		VirtualBrowsers []struct{ Name, URL string }
	}
	if err := yaml.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	browsers := map[string]string{}
	for _, b := range file.VirtualBrowsers {
		browsers[b.Name] = b.URL
	}
	return browsers, nil
}
