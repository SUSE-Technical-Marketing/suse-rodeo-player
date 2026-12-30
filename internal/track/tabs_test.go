package track

import (
	"fmt"
	"strings"
	"testing"
)

func TestSites(t *testing.T) {
	dir := t.TempDir()
	load := func(tabs string) (string, error) {
		write(t, dir+"/01-a/assignment.md", "---\ntabs:\n"+tabs+"\n---\n")
		c, err := Load(dir, false)
		if err != nil {
			return "", err
		}
		tab, port := c[0].Tabs[0], 0
		if tab.Port != nil {
			port = *tab.Port
		}
		return fmt.Sprintf("%s %d %s|%s|%s %v", tab.Hostname, port, tab.Path, tab.URL, tab.Machine(), tab.NewWindow), nil
	}
	if _, err := load(`- {title: R, type: browser, hostname: rancher}`); err == nil || !strings.Contains(err.Error(), `no "rancher"`) {
		t.Error("a browser tab without config.yml:", err)
	}
	write(t, dir+"/config.yml", "version: '3'\nvirtualbrowsers:\n- name: rancher\n  url: https://rancher.manager.${_SANDBOX_ID}.instruqt.io\nvirtualmachines:\n- name: manager\n")
	for tab, want := range map[string]string{
		`{type: browser, hostname: rancher}`: "rancher.manager 443 ||manager false",
		`{type: website, hostname: aria, url: "https://aria.vega.$_SANDBOX_ID.instruqt.io/a?b=1"}`:     "aria.vega 443 /a?b=1||vega false",
		`{type: website, url: "https://vega.k7q2mx.instruqt.io:8443"}`:                                 "vega 8443 ||vega false",
		`{type: website, url: "http://vega.k7q2mx.instruqt.io"}`:                                       "vega 80 ||vega false",
		`{type: website, url: "https://uplink.vega.${_SANDBOX_DNS}/a"}`:                                "uplink.vega 443 /a||vega false",
		`{type: website, url: "https://vega.$_SANDBOX_DNS:8443"}`:                                      "vega 8443 ||vega false",
		`{type: website, url: "https://uplink.vega.${_SANDBOX_DNS:-${_SANDBOX_ID}.instruqt.io}:81/a"}`: "uplink.vega 81 /a||vega false",
		`{type: website, url: "https://uplink.vega.${_SANDBOX_DNS-lab.example}"}`:                      "uplink.vega 443 ||vega false",
		`{type: website, url: "https://apps.rancher.io/", new_window: true}`:                           " 0 |https://apps.rancher.io/| true",
		`{type: website, url: "https://docs.rke2.io"}`:                                                 " 0 |https://docs.rke2.io| false",
		`{type: website, url: "http://example.com/"}`:                                                  " 0 |http://example.com/| true",
		`{type: service, hostname: vega, port: 80, new_window: true}`:                                  "vega 80 ||vega true",
	} {
		if got, err := load("- " + tab); err != nil || got != want {
			t.Errorf("%s:\n got %s %v\nwant %s", tab, got, err, want)
		}
	}
	if _, err := load(`- {type: terminal, hostname: vega, cmd: su - student}`); err != nil {
		t.Error(err)
	}
	if c, err := Load(dir, false); err != nil || c[0].Tabs[0].Cmd != "su - student" {
		t.Error(c, err)
	}
	for _, bad := range []string{`{type: website}`, `{type: website, url: "javascript:alert(1)"}`, `{type: website, url: "/x"}`, `{type: website, url: "https://a.${_SANDBOX_DNSX}"}`, `{type: website, url: "https://a.${OTHER}/"}`, `{type: browser, hostname: other}`} {
		if got, err := load("- " + bad); err == nil || !strings.Contains(err.Error(), "01-a") {
			t.Errorf("%s gives %s %v", bad, got, err)
		}
	}
}
