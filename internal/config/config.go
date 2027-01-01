// Package config reads the player's one configuration file.
//
// The file is the contract with whatever installs the player (rodeo-cli): that
// side writes it, this side only reads it. An unknown key is an error, so an
// installer that is ahead of the player fails at once and says why.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/machine"
)

// How long one check may run, in seconds.
const (
	DefaultCheckTimeout = 120
	MinCheckTimeout     = 10
	MaxCheckTimeout     = 3600
)

// Config is the whole configuration. docs/configuration.md documents every key.
type Config struct {
	TrackDir string `json:"track_dir"`
	StateDir string `json:"state_dir"`
	Title    string `json:"title"`
	Listen   string `json:"listen"`
	Port     int    `json:"port"`

	// Host is what the track calls this machine: check-<host>, and a tab's hostname.
	Host         string `json:"host"`
	Home         string `json:"home"`
	Kubeconfig   string `json:"kubeconfig"`
	SandboxID    string `json:"sandbox_id"`
	CheckTimeout int    `json:"check_timeout"`
	Environment
	// Machines are the lab's other machines, by the name the track has for them.
	Machines map[string]Machine `json:"machines"`

	// PublicName is the player's name on the network.
	PublicName string `json:"public_name"`
	Front      Front  `json:"front"`
	// Sites are the lab's websites behind the front door, by a tab's port, or
	// <machine>:<port>. A site of a machine that Instruqt gives a name of its own
	// is <site>.<machine>:<port>.
	Sites map[string]Site `json:"sites"`
	// TabURLs has, by the same names, addresses that students reach without the
	// front door.
	TabURLs     map[string]string `json:"tab_urls"`
	TerminalURL string            `json:"terminal_url"` // "" = no terminal
	FilesURL    string            `json:"files_url"`    // "" = no editor tabs

	// AuthFile holds the lab's secret and link token. "" = no login.
	AuthFile string `json:"auth_file"`
	// Probes maps a tab's port, "terminal" or "editor" to an address on the lab
	// network that answers while that part is up. Those of another machine have
	// its name before them: <machine>:terminal. A site needs none: that is its
	// upstream, unless this has "" for it.
	Probes map[string]string `json:"probes"`

	// Track is false for a lab without chapters: its tabs and a guide link.
	Track bool `json:"track"`
	// TrackScripts has the player run the track's own setup and cleanup. They
	// build the lab, so not where the installer does that itself.
	TrackScripts bool `json:"track_scripts"`
	// Troubleshoot gives whoever has the lab link root shells on all machines and
	// the output of all scripts, passwords and all.
	Troubleshoot bool `json:"troubleshoot"`
	// RootTabs has terminal and editor tabs work as root, like on Instruqt, and a
	// terminal start the command that its tab has. Without it both are the student's.
	RootTabs        bool   `json:"root_tabs"`
	GuideURL        string `json:"guide_url"`
	CredentialsFile string `json:"credentials_file"`
	// CredentialVariables are sign-ins that the track's own scripts make up.
	CredentialVariables []CredentialVariables `json:"credential_variables"`
	LabTabs             []LabTab              `json:"lab_tabs"`
}

// Environment is what the scripts of a machine get besides the player's own.
type Environment struct {
	// EnvFile is a file on that machine, for bash to read before each script.
	EnvFile   string            `json:"env_file"`
	Variables map[string]string `json:"environment"` // these win over the file's
}

// Machine is one of the lab's other machines, reached with ssh. Both addresses
// are [user@]host.
type Machine struct {
	Student string `json:"student"` // for terminal and editor tabs, with the student's key; "" = none here
	Scripts string `json:"scripts"` // for the track's scripts, with root's key; "" = none here
	Environment
}

// CredentialVariables name the variables that hold a sign-in to a product, and the
// machine whose scripts set them ("" = the lab host).
type CredentialVariables struct {
	Label    string `json:"label"`
	Machine  string `json:"machine"`
	User     string `json:"user"`
	Password string `json:"password"`
}

// LabTab is a tab of the lab itself, shown where a chapter names none.
type LabTab struct {
	Title    string `json:"title"`
	Type     string `json:"type"`
	Port     *int   `json:"port"`
	Hostname string `json:"hostname"`
	Path     string `json:"path"`
	Cmd      string `json:"cmd"` // of a terminal: see track.Tab
}

func defaults() Config {
	return Config{
		Title:        "SUSE Virtualization Rodeo",
		Listen:       "127.0.0.1",
		Port:         8680,
		Host:         "kvm-host",
		Home:         "/root",
		Kubeconfig:   "/root/.rodeo/harvester-kubeconfig",
		CheckTimeout: DefaultCheckTimeout,
		TerminalURL:  "/terminal",
		FilesURL:     "/files",
		Front:        Front{Listen: ":443", PublicPort: 443, DataDir: "/var/lib/rodeo-player-front", StudentPort: 7682},
		Track:        true, RootTabs: true,
	}
}

// Load reads and checks the file at path.
func Load(path string) (*Config, error) {
	f, err := os.Open(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	defer f.Close() //nolint:errcheck // only read
	c, err := parse(f)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return c, nil
}

func parse(r io.Reader) (*Config, error) {
	c := defaults()
	d := json.NewDecoder(r)
	d.DisallowUnknownFields()
	if err := d.Decode(&c); err != nil {
		return nil, err
	}
	return &c, c.Validate()
}

// Validate reports the first thing that cannot work.
func (c *Config) Validate() error {
	switch {
	case c.TrackDir == "":
		return errors.New("track_dir is missing")
	case c.StateDir == "":
		return errors.New("state_dir is missing")
	case c.CheckTimeout < MinCheckTimeout || c.CheckTimeout > MaxCheckTimeout:
		return fmt.Errorf("check_timeout must be whole seconds from %d to %d, not %d", MinCheckTimeout, MaxCheckTimeout, c.CheckTimeout)
	}
	if err := c.validateSites(); err != nil {
		return err
	}
	if err := c.validate(); err != nil {
		return err
	}
	for name, m := range c.Machines {
		if err := m.validate(name, c.Host); err != nil {
			return fmt.Errorf("machines: %s: %w", name, err)
		}
	}
	for _, v := range c.CredentialVariables {
		if err := v.validate(c); err != nil {
			return fmt.Errorf("credential_variables: %q: %w", v.Label, err)
		}
	}
	for _, t := range c.LabTabs {
		if err := c.CheckTab(t.Type, t.Hostname); err != nil {
			return fmt.Errorf("lab_tabs: %s: %w", t.Title, err)
		}
	}
	return nil
}

var (
	machineName = regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9-]*$`)
	variable    = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

func (m *Machine) validate(name, host string) error {
	switch {
	case name == host:
		return errors.New("this is the lab host itself")
	case !machineName.MatchString(name):
		return errors.New("a name has letters, digits and dashes")
	case m.Student != "" && !machine.Valid(m.Student):
		return fmt.Errorf("student: %q is not [user@]host", m.Student)
	case m.Scripts != "" && !machine.Valid(m.Scripts):
		return fmt.Errorf("scripts: %q is not [user@]host", m.Scripts)
	}
	return m.Environment.validate()
}

func (v *CredentialVariables) validate(c *Config) error {
	if v.Label == "" {
		return errors.New("label is missing")
	}
	for _, name := range []string{v.User, v.Password} {
		if !variable.MatchString(name) {
			return fmt.Errorf("%q is not the name of a variable", name)
		}
	}
	if _, known := c.Machines[v.Machine]; !known && !c.Local(v.Machine) {
		return c.unknown(v.Machine)
	}
	return nil
}

func (e *Environment) validate() error {
	if e.EnvFile != "" && !filepath.IsAbs(e.EnvFile) {
		return fmt.Errorf("env_file: %q is not a full path", e.EnvFile)
	}
	for k := range e.Variables {
		if !variable.MatchString(k) {
			return fmt.Errorf("environment: bad name %q", k)
		}
	}
	return nil
}

// Local reports whether the track means the lab host by this name.
func (c *Config) Local(hostname string) bool { return hostname == "" || hostname == c.Host }

// CheckTab reports why a tab for hostname cannot work: a machine nobody knows
// must not turn into a tab on the wrong one.
func (c *Config) CheckTab(kind, hostname string) error {
	if c.Local(hostname) {
		return nil
	}
	m, known := c.Machines[hostname]
	switch {
	case !known:
		return c.unknown(hostname)
	case (kind == "terminal" || kind == "code") && c.RootTabs && m.Scripts != "":
	case (kind == "terminal" || kind == "code") && m.Student == "":
		return fmt.Errorf("machine %q has no address for the student", hostname)
	}
	return nil
}

// CheckScript reports why a script for hostname cannot run.
func (c *Config) CheckScript(hostname string) error {
	if c.Local(hostname) {
		return nil
	}
	m, known := c.Machines[hostname]
	switch {
	case !known:
		return c.unknown(hostname)
	case m.Scripts == "":
		return fmt.Errorf("machine %q has no address for scripts", hostname)
	}
	return nil
}

func (c *Config) unknown(hostname string) error {
	names := append([]string{c.Host}, slices.Sorted(maps.Keys(c.Machines))...)
	return fmt.Errorf("no machine %q here, only %s", hostname, strings.Join(names, ", "))
}

// TabURL is the public address of a port of a machine, "" when it has none. A
// name that is no machine's counts as the lab host: links in a track have those.
// Not so a site's name, <site>.<machine>: another page is no answer to that.
func (c *Config) TabURL(hostname, port string) string {
	if _, other := c.Machines[hostname]; other || strings.Contains(hostname, ".") {
		port = hostname + ":" + port
	}
	if s, ok := c.Sites[port]; ok {
		return c.Origin(s.Host) + "/"
	}
	return c.TabURLs[port]
}
