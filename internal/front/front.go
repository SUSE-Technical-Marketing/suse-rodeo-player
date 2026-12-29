// Package front is the lab's front door: the only part that listens on the
// network. It has HTTPS for the public names, asks the player whether someone is
// signed in, and passes requests on to the player, to the student's terminal and
// files, and to the lab's own websites.
//
// It is Caddy, as a library, with settings made from the player's. All that is
// Caddy's stays in this package.
package front

import (
	"crypto/tls"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net"
	"os"
	"regexp"
	"slices"
	"strconv"

	"github.com/caddyserver/caddy/v2"
	// The parts of Caddy that the settings below name.
	_ "github.com/caddyserver/caddy/v2/modules/caddyhttp"
	_ "github.com/caddyserver/caddy/v2/modules/caddyhttp/headers"
	_ "github.com/caddyserver/caddy/v2/modules/caddyhttp/reverseproxy"
	_ "github.com/caddyserver/caddy/v2/modules/caddypki"
	_ "github.com/caddyserver/caddy/v2/modules/caddytls"
	_ "github.com/caddyserver/caddy/v2/modules/filestorage"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/config"
)

// Start opens the front door. It stays open until Stop, or the program ends.
func Start(cfg *config.Config) error {
	settings, err := caddyConfig(cfg)
	if err != nil {
		return err
	}
	raw, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	// Caddy keeps a file of its own beside its storage, by default in the home.
	if err := os.Setenv("XDG_DATA_HOME", cfg.Front.DataDir); err != nil {
		return err
	}
	return caddy.Load(raw, true)
}

// Stop closes the front door.
func Stop() error { return caddy.Stop() }

// object is a piece of Caddy's JSON: https://caddyserver.com/docs/json/
type object map[string]any

func caddyConfig(cfg *config.Config) (object, error) {
	if cfg.AuthFile == "" {
		return nil, errors.New("the front door needs auth_file: without a login the lab would be open to the network")
	}
	server := object{
		"listen":    []string{cfg.Front.Listen},
		"protocols": []string{"h1", "h2"},
	}
	names := []string{cfg.PublicName}
	routes := []object{forName(cfg.PublicName, playerRoutes(cfg))}
	hosts := map[string]config.Site{} // two tabs may show the same site
	for _, s := range cfg.Sites {
		hosts[s.Host] = s
	}
	for _, host := range slices.Sorted(maps.Keys(hosts)) {
		site, err := siteRoutes(cfg, hosts[host])
		if err != nil {
			return nil, err
		}
		names = append(names, host)
		routes = append(routes, forName(host, site))
	}
	server["routes"] = routes

	apps := object{"http": object{"servers": object{"front": server}}}
	if cfg.Front.Certificate != "" {
		if err := covers(cfg.Front, names); err != nil {
			return nil, err
		}
		// Off altogether, or Caddy asks the internet for what it misses.
		server["automatic_https"] = object{"disable": true}
		server["tls_connection_policies"] = []object{{}}
		apps["tls"] = object{"certificates": object{"load_files": []object{
			{"certificate": cfg.Front.Certificate, "key": cfg.Front.Key},
		}}}
	} else {
		// Nothing on port 80: the lab may have something there.
		server["automatic_https"] = object{"disable_redirects": true}
		apps["tls"] = object{"automation": object{"policies": []object{{"issuers": []object{{"module": "internal"}}}}}}
		apps["pki"] = object{"certificate_authorities": object{"local": object{"install_trust": false}}}
	}
	return object{
		"admin":   object{"disabled": true, "config": object{"persist": false}},
		"logging": object{"logs": object{"default": object{"level": "WARN"}}},
		"storage": object{"module": "file_system", "root": cfg.Front.DataDir},
		"apps":    apps,
	}, nil
}

// covers reports the first of the lab's names that the certificate is not for.
func covers(f config.Front, names []string) error {
	pair, err := tls.LoadX509KeyPair(f.Certificate, f.Key)
	if err != nil {
		return err
	}
	for _, name := range names {
		if err := pair.Leaf.VerifyHostname(name); err != nil {
			return fmt.Errorf("%s: %w", f.Certificate, err)
		}
	}
	return nil
}

func forName(host string, routes []object) object {
	return object{
		"match":    []object{{"host": []string{host}}},
		"handle":   []object{{"handler": "subroute", "routes": routes}},
		"terminal": true,
	}
}

// signedInExcept asks the player about every request but those to the paths
// given. An answer other than "yes" goes to the browser as it is.
func signedInExcept(cfg *config.Config, paths ...string) object {
	ask := proxy(player(cfg))
	ask["rewrite"] = object{"method": "GET", "uri": "/_auth"}
	ask["headers"] = object{"request": object{"set": object{
		"X-Forwarded-Method": []string{"{http.request.method}"},
		"X-Forwarded-Uri":    []string{"{http.request.uri}"},
	}}}
	ask["handle_response"] = []object{{
		"match":  object{"status_code": []int{2}}, // 2xx: on to the next route
		"routes": []object{{"handle": []object{{"handler": "vars"}}}},
	}}
	return object{
		"match":  []object{{"not": []object{{"path": paths}}}},
		"handle": []object{ask},
	}
}

func player(cfg *config.Config) string {
	return net.JoinHostPort(cfg.Listen, strconv.Itoa(cfg.Port))
}

func proxy(address string) object {
	return object{"handler": "reverse_proxy", "upstreams": []object{{"dial": address}}}
}

func playerRoutes(cfg *config.Config) []object {
	return []object{
		signedInExcept(cfg, "/enter", "/auth/hop", "/favicon.ico"),
		{
			"match":    []object{{"path": []string{"/terminal", "/files/*"}}},
			"handle":   []object{proxy(net.JoinHostPort("127.0.0.1", strconv.Itoa(cfg.Front.StudentPort)))},
			"terminal": true,
		},
		{"handle": []object{proxy(player(cfg))}},
	}
}

func siteRoutes(cfg *config.Config, s config.Site) ([]object, error) {
	u, err := s.UpstreamURL()
	if err != nil {
		return nil, err
	}
	port := u.Port()
	if port == "" {
		port = map[string]string{"http": "80", "https": "443"}[u.Scheme]
	}
	site := proxy(net.JoinHostPort(u.Hostname(), port))
	request, answer := asItself(cfg, s, u.Scheme)
	if u.Scheme == "https" { // the products sign their own certificates
		tls := object{"insecure_skip_verify": true}
		if s.UpstreamHost != "" {
			tls["server_name"] = s.UpstreamHost
		}
		site["transport"] = object{"protocol": "http", "tls": tls}
	}
	answer["Content-Security-Policy"] = []object{{
		"search_regexp": `(?i)(^|[;,])\s*frame-ancestors[^;,]*`, "replace": "$1",
	}}
	site["headers"] = object{
		"request": request,
		// Products refuse to be shown in a frame in two ways. Neither is any use
		// here, where the player is what frames them.
		"response": object{
			"delete":  []string{"X-Frame-Options"},
			"replace": answer,
		},
	}
	// In its place, and a policy of its own: the player and no other site.
	framing := object{"handler": "headers", "response": object{
		"deferred": true,
		"add":      object{"Content-Security-Policy": []string{"frame-ancestors " + cfg.Origin(cfg.PublicName)}},
	}}
	return []object{
		signedInExcept(cfg, "/.rodeo/auth"),
		{
			"match":    []object{{"path": []string{"/.rodeo/auth"}}},
			"handle":   []object{proxy(player(cfg))},
			"terminal": true,
		},
		{"handle": []object{framing, site}},
	}, nil
}

// asItself is what changes in a request, and in the headers of its answer, for
// the site to be on its own name. Mostly that is the public one, with the port:
// Rancher and Harvester make links to themselves from it.
func asItself(cfg *config.Config, s config.Site, scheme string) (request, answer object) {
	if s.UpstreamHost == "" {
		return object{"set": object{"Host": []string{"{http.request.hostport}"}}}, object{}
	}
	public := cfg.Origin(s.Host)
	inside := []object{{"search_regexp": "^" + regexp.QuoteMeta(public) + "(/|$)", "replace": scheme + "://" + s.UpstreamHost + "$1"}}
	return object{
		"set":     object{"Host": []string{s.UpstreamHost}},
		"replace": object{"Origin": inside, "Referer": inside}, // sites refuse a form from elsewhere
	}, object{
		"Location": []object{{"search_regexp": `^(?i:https?://` + regexp.QuoteMeta(s.UpstreamHost) + `)(?::\d+)?([/?#]|$)`, "replace": public + "$1"}},
		// A browser refuses a cookie for another domain than it is on.
		"Set-Cookie": []object{{"search_regexp": `(?i);\s*domain=[^;]*`, "replace": ""}},
	}
}
