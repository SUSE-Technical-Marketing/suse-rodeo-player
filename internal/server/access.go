package server

import (
	_ "embed"
	"net"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/auth"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/config"
)

var (
	//go:embed locked.html
	lockedPage []byte
	//go:embed toomany.html
	tooManyPage []byte
)

// access is the lab's lock. Package auth explains the sign-in and the hop.
type access struct {
	auth     *auth.Auth // nil: no login
	origin   func(name string) string
	player   string            // the player's public name
	sites    map[string]string // the sites' public names, by their keys
	failures *auth.Limiter
}

func newAccess(cfg *config.Config) (*access, error) {
	a := &access{origin: cfg.Origin, player: cfg.PublicName, sites: map[string]string{}, failures: auth.NewLimiter(20, 10*time.Minute, 10_000)}
	for key, site := range cfg.Sites {
		a.sites[key] = site.Host
	}
	if cfg.AuthFile == "" {
		return a, nil
	}
	var err error
	a.auth, err = auth.Load(cfg.AuthFile)
	return a, err
}

// publicName is the name the browser asked for. The front door passes it on.
func publicName(r *http.Request) string {
	host := r.Header.Get("X-Forwarded-Host")
	if host == "" {
		host = r.Host
	}
	host, _, _ = strings.Cut(host, ",")
	host, _, _ = strings.Cut(strings.TrimSpace(host), ":")
	return strings.ToLower(host)
}

// source is the student's address: the last one in X-Forwarded-For, which the
// front door added itself.
func source(r *http.Request) string {
	list := strings.Split(strings.Join(r.Header.Values("X-Forwarded-For"), ","), ",")
	if last := strings.TrimSpace(list[len(list)-1]); last != "" {
		return last
	}
	host, _, _ := net.SplitHostPort(r.RemoteAddr)
	return host
}

func (a *access) signedIn(r *http.Request, host string) bool {
	if a.auth == nil {
		return true
	}
	c, err := r.Cookie(auth.Cookie)
	return err == nil && a.auth.CookieOK(host, c.Value, time.Now())
}

// site is the key of the site with this public name, or "".
func (a *access) site(host string) string {
	for key, name := range a.sites {
		if name == host {
			return key
		}
	}
	return ""
}

// safeReturn is a path on the same host to go back to, never another site.
// Browsers read a backslash as a slash and leave out tabs and line ends, so
// "/\t/evil.example" would be one.
func safeReturn(path string) string {
	if !strings.HasPrefix(path, "/") || strings.HasPrefix(path, "//") ||
		strings.ContainsFunc(path, func(r rune) bool { return r == '\\' || r <= ' ' || r >= 0x7f }) {
		return "/"
	}
	return path
}

// redirect sends the browser on, signed in to host unless that is "".
func (a *access) redirect(w http.ResponseWriter, to, host string) {
	if host != "" {
		http.SetCookie(w, &http.Cookie{
			Name: auth.Cookie, Value: a.auth.NewCookie(host, time.Now()), MaxAge: int(auth.Session.Seconds()),
			Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode,
		})
	}
	h := w.Header()
	h.Set("Location", to)
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer") // the hop has a ticket in its address
	w.WriteHeader(http.StatusFound)
}

func locked(w http.ResponseWriter) {
	send(w, http.StatusUnauthorized, "text/html; charset=utf-8", lockedPage)
}

// handle answers the sign-in routes, and everyone who is not signed in. It
// returns false when the request is the player's to answer.
func (a *access) handle(w http.ResponseWriter, r *http.Request) bool {
	if a.auth == nil {
		return false
	}
	host, player, query := publicName(r), a.player, r.URL.Query()
	site := a.site(host)
	switch path := r.URL.Path; {
	case path == "/enter" && host == player:
		a.enter(w, r, query.Get("t"))
	case path == "/_auth": // the front door asks this about every request, on every name
		switch {
		case a.signedIn(r, host):
			send(w, http.StatusOK, "text/plain", []byte("ok"))
		case site != "":
			back := url.Values{"to": {site}, "r": {safeReturn(r.Header.Get("X-Forwarded-Uri"))}}
			a.redirect(w, a.origin(player)+"/auth/hop?"+back.Encode(), "")
		default:
			locked(w)
		}
	case path == "/auth/hop" && host == player:
		target := a.sites[query.Get("to")]
		if target == "" || !a.signedIn(r, player) {
			locked(w)
			break
		}
		back := url.Values{"ticket": {a.auth.NewTicket(target, time.Now())}, "r": {safeReturn(query.Get("r"))}}
		a.redirect(w, a.origin(target)+"/.rodeo/auth?"+back.Encode(), "")
	case path == "/.rodeo/auth" && site != "":
		if !a.auth.TicketOK(host, query.Get("ticket"), time.Now()) {
			locked(w)
			break
		}
		a.redirect(w, safeReturn(query.Get("r")), host)
	case path == "/healthz" || a.signedIn(r, player):
		return false
	case r.Method == http.MethodPost:
		fail(w, http.StatusUnauthorized, "open the lab link first")
	default:
		// Also when a request got here without passing the front door.
		locked(w)
	}
	return true
}

func (a *access) enter(w http.ResponseWriter, r *http.Request, token string) {
	from, now := source(r), time.Now()
	switch {
	case a.failures.Blocked(from, now):
		send(w, http.StatusTooManyRequests, "text/html; charset=utf-8", tooManyPage)
	case a.auth.TokenOK(token):
		a.failures.Cleared(from)
		a.redirect(w, "/", a.player)
	default:
		a.failures.Failed(from, now)
		locked(w)
	}
}
