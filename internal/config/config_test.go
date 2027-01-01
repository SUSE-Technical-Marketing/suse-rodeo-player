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
		`{"track_dir": "t", "state_dir": "s", "listen_public": true}`:                                                                                                                       "listen_public",
		`{"track_dir": "t", "state_dir": "s", "check_timeout": 9}`:                                                                                                                          "check_timeout",
		`{"track_dir": "t", "state_dir": "s", "check_timeout": 3601}`:                                                                                                                       "check_timeout",
		`{"track_dir": "t", "state_dir": "s", "check_timeout": 60.5}`:                                                                                                                       "check_timeout",
		`{"track_dir": "t", "state_dir": "s", "check_timeout": "120"}`:                                                                                                                      "check_timeout",
		`{"track_dir": "t", "state_dir": "s", "auth_file": "auth.json"}`:                                                                                                                    "public_name",
		`{"track_dir": "t", "state_dir": "s", "public_name": "A.example"}`:                                                                                                                  "small letters",
		`{"track_dir": "t", "state_dir": "s", "front": {"key": "k"}}`:                                                                                                                       "go together",
		`{"track_dir": "t", "state_dir": "s", "front": {"public_port": 0}}`:                                                                                                                 "public_port",
		`{"track_dir": "t", "state_dir": "s", "sites": {"443": {"host": "b", "upstream": "http://x"}}}`:                                                                                     "public_name",
		`{"track_dir": "t", "state_dir": "s", "public_name": "a", "sites": {"rancher": {"host": "b", "upstream": "http://x"}}}`:                                                             "<machine>:<port>",
		`{"track_dir": "t", "state_dir": "s", "public_name": "a", "sites": {"443": {"host": "a", "upstream": "http://x"}}}`:                                                                 "own name",
		`{"track_dir": "t", "state_dir": "s", "public_name": "a", "sites": {"443": {"host": "b{x}", "upstream": "http://x"}}}`:                                                              "small letters",
		`{"track_dir": "t", "state_dir": "s", "public_name": "a", "sites": {"443": {"host": "b", "upstream": "x:80"}}}`:                                                                     "upstream",
		`{"track_dir": "t", "state_dir": "s", "public_name": "a", "sites": {"443": {"host": "b", "upstream": "http://x/path"}}}`:                                                            "upstream",
		`{"track_dir": "t", "state_dir": "s", "public_name": "a", "sites": {"1": {"host": "b", "upstream": "http://x"}, "2": {"host": "b", "upstream": "http://y"}}}`:                       "already",
		`{"track_dir": "t", "state_dir": "s", "public_name": "a", "sites": {"1": {"host": "b", "upstream": "http://x", "upstream_host": "c"}, "2": {"host": "b", "upstream": "http://x"}}}`: "already",
		`{"track_dir": "t", "state_dir": "s", "public_name": "a", "sites": {"1": {"host": "b", "upstream": "http://x", "upstream_host": "c:80"}}}`:                                          "upstream_host",
		`{"track_dir": "t", "state_dir": "s", "machines": {"kvm-host": {}}}`:                                                                                                                "lab host itself",
		`{"track_dir": "t", "state_dir": "s", "machines": {"a.b": {}}}`:                                                                                                                     "letters",
		`{"track_dir": "t", "state_dir": "s", "machines": {"a": {"student": "-oProxyCommand=x"}}}`:                                                                                          "student",
		`{"track_dir": "t", "state_dir": "s", "machines": {"a": {"scripts": "root@"}}}`:                                                                                                     "scripts",
		`{"track_dir": "t", "state_dir": "s", "machines": {"a": {"environment": {"A B": "x"}}}}`:                                                                                            "environment",
		`{"track_dir": "t", "state_dir": "s", "environment": {"A-B": "x"}}`:                                                                                                                 "environment",
		`{"track_dir": "t", "state_dir": "s", "env_file": "lab.env"}`:                                                                                                                       "full path",
		`{"track_dir": "t", "state_dir": "s", "machines": {"a": {"env_file": "lab.env"}}}`:                                                                                                  "machines: a: env_file",
		`{"track_dir": "t", "state_dir": "s", "machines": {"a": {"root": "x"}}}`:                                                                                                            "root",
		`{"track_dir": "t", "state_dir": "s", "lab_tabs": [{"title": "T", "type": "terminal", "hostname": "vega"}]}`:                                                                        "only kvm-host",
		`{"track_dir": "t", "state_dir": "s", "root_tabs": false, "machines": {"vega": {"scripts": "x"}}, "lab_tabs": [{"type": "code", "hostname": "vega"}]}`:                              "no address for the student",
		`{"track_dir": "t", "state_dir": "s", "credential_variables": [{"user": "U", "password": "P"}]}`:                                                                                    "label is missing",
		`{"track_dir": "t", "state_dir": "s", "credential_variables": [{"label": "L", "user": "U"}]}`:                                                                                       `"L": "" is not the name`,
		`{"track_dir": "t", "state_dir": "s", "credential_variables": [{"label": "L", "user": "U", "password": "my pw"}]}`:                                                                  `"my pw" is not the name`,
		`{"track_dir": "t", "state_dir": "s", "credential_variables": [{"label": "L", "machine": "vega", "user": "U", "password": "P"}]}`:                                                   "only kvm-host",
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

func TestSites(t *testing.T) {
	c, err := parse(strings.NewReader(`{"track_dir": "t", "state_dir": "s", "public_name": "lab.example", "tab_urls": {"80": "https://w/"},
		"probes": {"vega:443": "", "terminal": "tcp://x:22"}, "machines": {"vega": {}},
		"sites": {"443": {"host": "a.lab.example", "upstream": "https://10.0.0.1"}, "vega:443": {"host": "v.lab.example", "upstream": "http://[fd00::1]:8080/"},
			"8": {"host": "h.lab.example", "upstream": "https://10.0.0.1", "upstream_host": "h.lan"}}}`))
	if err != nil {
		t.Fatal(err)
	}
	probe := func(key string) string {
		p := c.Probe(key)
		return p.Address + " " + p.Host + p.TLS
	}
	for _, got := range [][2]string{
		{c.TabURL("", "443"), "https://a.lab.example/"}, {c.TabURL("vega", "443"), "https://v.lab.example/"}, {c.TabURL("", "80"), "https://w/"},
		{probe("443"), "https://10.0.0.1 a.lab.example"}, {probe("vega:443"), " "}, {probe("8"), "https://10.0.0.1 h.lanh.lan"}, {probe("terminal"), "tcp://x:22 "}, {probe("80"), " "},
	} {
		if got[0] != got[1] {
			t.Errorf("got %q, want %q", got[0], got[1])
		}
	}
}

func TestOrigin(t *testing.T) {
	for front, want := range map[string]string{``: "https://r.example", `"public_port": 443`: "https://r.example", `"public_port": 8443`: "https://r.example:8443"} {
		c, err := parse(strings.NewReader(`{"track_dir": "t", "state_dir": "s", "public_name": "example", "front": {` + front + `}, "sites": {"443": {"host": "r.example", "upstream": "http://x"}}}`))
		if err != nil {
			t.Fatal(err)
		}
		if got := c.Origin("r.example"); got != want || c.TabURL("", "443") != want+"/" {
			t.Errorf("%s: %s, and a tab at %s", front, got, c.TabURL("", "443"))
		}
	}
}
