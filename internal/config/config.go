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
	"os"
	"path/filepath"
)

// How long one check may run, in seconds.
const (
	DefaultCheckTimeout = 120
	MinCheckTimeout     = 10
	MaxCheckTimeout     = 3600
)

// Config is the whole configuration. README.md documents every key.
type Config struct {
	TrackDir string `json:"track_dir"`
	StateDir string `json:"state_dir"`
	Title    string `json:"title"`
	Listen   string `json:"listen"`
	Port     int    `json:"port"`

	// Host picks the scripts (check-<host>) and names this machine in editor tabs.
	Host         string `json:"host"`
	Home         string `json:"home"`
	Kubeconfig   string `json:"kubeconfig"`
	SandboxID    string `json:"sandbox_id"`
	CheckTimeout int    `json:"check_timeout"`

	// TabURLs maps a tab's port to the address the browser opens for it: the
	// public name, never the lab address.
	TabURLs     map[string]string `json:"tab_urls"`
	TerminalURL string            `json:"terminal_url"` // "" = no terminal
	FilesURL    string            `json:"files_url"`    // "" = no editor tabs

	// AuthFile holds the lab's secret and link token. "" = no login.
	AuthFile string `json:"auth_file"`
	// Hosts are the public names: "player", and one per product.
	Hosts map[string]string `json:"hosts"`
	// Probes maps a tab's port, "terminal" or "editor" to an address on the lab
	// network that answers while that part is up.
	Probes map[string]string `json:"probes"`

	// Track is false for a lab without chapters: its tabs and a guide link.
	Track           bool     `json:"track"`
	GuideURL        string   `json:"guide_url"`
	CredentialsFile string   `json:"credentials_file"`
	LabTabs         []LabTab `json:"lab_tabs"`
}

// LabTab is a tab of the lab itself, shown where a chapter names none.
type LabTab struct {
	Title    string `json:"title"`
	Type     string `json:"type"`
	Port     *int   `json:"port"`
	Hostname string `json:"hostname"`
	Path     string `json:"path"`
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
		Track:        true,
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
	case c.AuthFile != "" && c.Hosts["player"] == "":
		return errors.New("auth_file needs hosts.player")
	}
	return nil
}
