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
		`{"track_dir": "t", "state_dir": "s", "listen_public": true}`:    "listen_public",
		`{"track_dir": "t", "state_dir": "s", "check_timeout": 9}`:       "check_timeout",
		`{"track_dir": "t", "state_dir": "s", "check_timeout": 3601}`:    "check_timeout",
		`{"track_dir": "t", "state_dir": "s", "check_timeout": 60.5}`:    "check_timeout",
		`{"track_dir": "t", "state_dir": "s", "check_timeout": "120"}`:   "check_timeout",
		`{"track_dir": "t", "state_dir": "s", "auth_file": "auth.json"}`: "hosts.player",
	} {
		if _, err := parse(strings.NewReader(body)); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s gives %v", body, err)
		}
	}
}
