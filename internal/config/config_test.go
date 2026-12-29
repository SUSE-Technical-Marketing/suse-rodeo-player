package config

import (
	"strings"
	"testing"
)

func TestParse(t *testing.T) {
	c, err := parse(strings.NewReader(`{"track_dir": "t", "state_dir": "s"}`))
	if err != nil {
		t.Fatal(err)
	}
	if c.Port != 8680 || c.Listen != "127.0.0.1" || c.CheckTimeout != 120 || !c.Track || c.Host != "kvm-host" {
		t.Errorf("defaults: %+v", c)
	}
	for body, want := range map[string]string{
		`{"state_dir": "s"}`: "track_dir",
		`{"track_dir": "t"}`: "state_dir",
		`{"track_dir": "t", "state_dir": "s", "listen_public": true}`:                                                                      "listen_public",
		`{"track_dir": "t", "state_dir": "s", "check_timeout": 9}`:                                                                         "check_timeout",
		`{"track_dir": "t", "state_dir": "s", "check_timeout": 3601}`:                                                                      "check_timeout",
		`{"track_dir": "t", "state_dir": "s", "check_timeout": 60.5}`:                                                                      "check_timeout",
		`{"track_dir": "t", "state_dir": "s", "check_timeout": "120"}`:                                                                     "check_timeout",
		`{"track_dir": "t", "state_dir": "s", "auth_file": "auth.json"}`:                                                                   "hosts.player",
		`{"track_dir": "t", "state_dir": "s", "machines": {"kvm-host": {}}}`:                                                               "lab host itself",
		`{"track_dir": "t", "state_dir": "s", "machines": {"a.b": {}}}`:                                                                    "letters",
		`{"track_dir": "t", "state_dir": "s", "machines": {"a": {"student": "-oProxyCommand=x"}}}`:                                         "student",
		`{"track_dir": "t", "state_dir": "s", "machines": {"a": {"scripts": "root@"}}}`:                                                    "scripts",
		`{"track_dir": "t", "state_dir": "s", "machines": {"a": {"environment": {"A B": "x"}}}}`:                                           "environment",
		`{"track_dir": "t", "state_dir": "s", "machines": {"a": {"root": "x"}}}`:                                                           "root",
		`{"track_dir": "t", "state_dir": "s", "lab_tabs": [{"title": "T", "type": "terminal", "hostname": "vega"}]}`:                       "only kvm-host",
		`{"track_dir": "t", "state_dir": "s", "machines": {"vega": {"scripts": "x"}}, "lab_tabs": [{"type": "code", "hostname": "vega"}]}`: "no address for the student",
	} {
		if _, err := parse(strings.NewReader(body)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s gives %v", body, err)
		}
	}
}

func TestMachines(t *testing.T) {
	c, err := parse(strings.NewReader(`{"track_dir": "t", "state_dir": "s", "tab_urls": {"443": "https://a/", "vega:443": "https://b/", "rancher.vega:443": "https://r/"},
		"machines": {"vega": {"student": "root@192.168.122.9"}, "polaris": {"scripts": "root@polaris"}},
		"lab_tabs": [{"type": "terminal", "hostname": "vega"}, {"type": "service", "port": 443, "hostname": "polaris"}]}`))
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{"": "https://a/", "kvm-host": "https://a/", "vega": "https://b/", "polaris": "", "old-name": "https://a/", "rancher.vega": "https://r/", "other.vega": ""} {
		if got := c.TabURL(name, "443"); got != want {
			t.Errorf("%s: %q", name, got)
		}
	}
	for name, ok := range map[string]bool{"kvm-host": true, "polaris": true, "vega": false, "vega.sh": false} {
		if err := c.CheckScript(name); (err == nil) != ok {
			t.Error(name, err)
		}
	}
}
