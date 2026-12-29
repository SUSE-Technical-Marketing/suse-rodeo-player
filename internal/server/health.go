package server

import (
	"crypto/tls"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/config"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/track"
)

const (
	healthTTL    = 5 * time.Second // an answer is reused this long, however many pages ask
	probeTimeout = 3 * time.Second
)

// health tells whether the tabs of the current chapter answer. The probes go
// straight to the lab's own addresses, not through the front door.
type health struct {
	player *player
	probe  func(config.Probe) bool

	mu   sync.Mutex // held through a round: never two at once
	view *healthView
	at   time.Time
}

type (
	healthView struct {
		Checked bool         `json:"checked"`
		Ready   bool         `json:"ready"`
		Items   []healthItem `json:"items"`
		Setup   string       `json:"setup"` // waiting, running, done or failed
		Chapter int          `json:"chapter"`
	}
	healthItem struct {
		Name string `json:"name"`
		OK   *bool  `json:"ok"` // null: nothing to probe
	}
)

func (h *health) get() *healthView {
	h.mu.Lock()
	defer h.mu.Unlock()
	if h.view == nil || time.Since(h.at) >= healthTTL {
		h.view, h.at = h.look(), time.Now()
	}
	return h.view
}

func (h *health) look() *healthView {
	p := h.player
	pos, busy, _, last := p.now()
	tabs := p.labTabs(pos.Current)
	v := &healthView{Items: make([]healthItem, len(tabs)), Setup: "waiting", Chapter: pos.Current}
	var probes sync.WaitGroup
	for i, t := range tabs {
		v.Items[i].Name = t.Title
		if ask := p.cfg.Probe(p.probeKey(t)); ask.Address != "" {
			probes.Go(func() {
				ok := h.probe(ask)
				v.Items[i].OK = &ok
			})
		}
	}
	probes.Wait()
	v.Ready = true
	for _, item := range v.Items {
		if item.OK != nil {
			v.Checked = true
			v.Ready = v.Ready && *item.OK
		}
	}
	v.Ready = v.Ready && v.Checked
	switch {
	case pos.Entered || len(p.runner.Chapters) == 0:
		v.Setup = "done"
	case busy == "enter":
		v.Setup = "running"
	case last != nil && last.Action == "enter" && !last.OK:
		v.Setup = "failed"
	}
	return v
}

func (p *player) probeKey(t track.Tab) string {
	var part string
	switch {
	case t.Type == "terminal":
		part = "terminal"
	case t.Type == "code":
		part = "editor"
	case t.Port != nil:
		part = strconv.Itoa(*t.Port)
	}
	if name := p.elsewhere(t.Hostname); name != "" {
		return name + ":" + part
	}
	return part
}

// probe reports whether the address answers with anything but a server error. A
// tcp://host:port only has to accept a connection: for ssh.
func probe(p config.Probe) bool {
	if address, ok := strings.CutPrefix(p.Address, "tcp://"); ok {
		conn, err := net.DialTimeout("tcp", address, probeTimeout)
		if err != nil {
			return false
		}
		_ = conn.Close()
		return true
	}
	req, err := http.NewRequest(http.MethodGet, p.Address, nil)
	if err != nil {
		return false
	}
	req.Host = p.Host
	req.Header.Set("User-Agent", "rodeo-player-health")
	// A redirect to another name is an answer. That name may only exist for browsers.
	stay := func(next *http.Request, before []*http.Request) error {
		if next.URL.Host != before[0].URL.Host || len(before) > 9 {
			return http.ErrUseLastResponse
		}
		return nil
	}
	client := &http.Client{Timeout: probeTimeout, CheckRedirect: stay, Transport: &http.Transport{
		DisableKeepAlives: true,
		// The lab's products sign their own certificates. Nothing is sent to them.
		TLSClientConfig: &tls.Config{InsecureSkipVerify: true, ServerName: p.TLS}, //nolint:gosec // see above
	}}
	res, err := client.Do(req)
	if err != nil {
		return false
	}
	_ = res.Body.Close()
	return res.StatusCode < 500
}
