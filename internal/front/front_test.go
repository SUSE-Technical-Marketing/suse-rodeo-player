package front

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"io"
	"math/big"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/config"
)

func port(t *testing.T, address string) int {
	u, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	n, _ := strconv.Atoi(u.Port())
	return n
}

func freeAddress(t *testing.T) string {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	return l.Addr().String()
}

// certificate writes a certificate for these names, and its key.
func certificate(t *testing.T, names ...string) (certFile, keyFile string, pool *x509.CertPool) {
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	c := &x509.Certificate{SerialNumber: big.NewInt(1), Subject: pkix.Name{CommonName: "given"}, DNSNames: names,
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().Add(time.Hour), IsCA: true, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, c, c, key.Public(), key)
	if err != nil {
		t.Fatal(err)
	}
	keyDER, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		t.Fatal(err)
	}
	certFile, keyFile, pool = t.TempDir()+"/cert", t.TempDir()+"/key", x509.NewCertPool()
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	pool.AppendCertsFromPEM(certPEM)
	if os.WriteFile(certFile, certPEM, 0o600) != nil ||
		os.WriteFile(keyFile, pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: keyDER}), 0o600) != nil {
		t.Fatal("cannot write the certificate")
	}
	return certFile, keyFile, pool
}

func TestFront(t *testing.T) {
	say := func(name string) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path != "/_auth" {
				_, _ = io.WriteString(w, name+" "+r.Host+r.URL.Path)
				return
			}
			if r.Header.Get("Cookie") != "in=1" {
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = io.WriteString(w, "no "+r.Header.Get("X-Forwarded-Host")+r.Header.Get("X-Forwarded-Uri")+" "+r.Header.Get("X-Forwarded-For"))
			}
		}
	}
	player, student := httptest.NewServer(say("player")), httptest.NewServer(say("student"))
	site := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header()["Content-Security-Policy"] = r.URL.Query()["csp"]
		say("site")(w, r)
	}))
	// One that only knows the name it has on the lab network.
	inside := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Location", r.URL.Query().Get("to"))
		w.Header().Set("Set-Cookie", "S=1; Path=/; Domain=harbor.lan; Secure")
		_, _ = io.WriteString(w, strings.Join([]string{r.TLS.ServerName, r.Host, r.Header.Get("X-Forwarded-Host"), r.Header.Get("Origin"), r.Header.Get("Referer")}, " "))
	}))
	for _, s := range []*httptest.Server{player, student, site, inside} {
		t.Cleanup(s.Close)
	}
	// Caddy remembers certificates by name for as long as the program runs.
	address := freeAddress(t)
	lab := "lab" + address[strings.LastIndexByte(address, ':')+1:] + ".example"
	cfg := &config.Config{
		Listen: "127.0.0.1", Port: port(t, player.URL), PublicName: lab, AuthFile: "x",
		Front: config.Front{Listen: address, DataDir: t.TempDir(), StudentPort: port(t, student.URL)},
		Sites: map[string]config.Site{
			"443":            {Host: "r." + lab, Upstream: site.URL},
			"rancher.vm:443": {Host: "r." + lab, Upstream: site.URL},
			"8":              {Host: "h." + lab, Upstream: inside.URL, UpstreamHost: "harbor.lan"},
		},
	}
	t.Cleanup(func() { _ = Stop() })
	var pool *x509.CertPool
	get := func(address string, headers ...string) (int, string, http.Header) {
		t.Helper()
		client := http.Client{Transport: &http.Transport{
			DisableKeepAlives: true, TLSClientConfig: &tls.Config{RootCAs: pool, InsecureSkipVerify: pool == nil},
			DialContext: func(context.Context, string, string) (net.Conn, error) { return net.Dial("tcp", cfg.Front.Listen) },
		}}
		r, _ := http.NewRequest(http.MethodGet, address, nil)
		for i := 0; i < len(headers); i += 2 {
			r.Header.Set(headers[i], headers[i+1])
		}
		a, err := client.Do(r)
		if err != nil {
			return 0, err.Error(), nil
		}
		defer a.Body.Close()
		body, _ := io.ReadAll(a.Body)
		return a.StatusCode, string(body), a.Header
	}
	in := []string{"Cookie", "in=1"}

	// With a certificate of its own making, kept where it is told.
	if err := Start(cfg); err != nil {
		t.Fatal(err)
	}
	root, err := os.ReadFile(cfg.Front.DataDir + "/pki/authorities/local/root.crt")
	if err != nil {
		t.Fatal(err)
	}
	pool = x509.NewCertPool()
	pool.AppendCertsFromPEM(root)

	// It makes them in the background.
	for _, name := range []string{lab, "r." + lab, "h." + lab} {
		for end := time.Now().Add(10 * time.Second); ; time.Sleep(20 * time.Millisecond) {
			status, body, _ := get("https://"+name+"/", in...)
			if status == 200 {
				break
			}
			if time.Now().After(end) {
				t.Fatal(name, "has no certificate:", body)
			}
		}
	}

	for address, want := range map[string]string{
		"https://" + lab + "/":                "player " + lab + "/",
		"https://" + lab + "/terminal":        "student " + lab + "/terminal",
		"https://" + lab + "/files/tree":      "student " + lab + "/files/tree",
		"https://" + lab + "/terminal/x":      "player " + lab + "/terminal/x",
		"https://r." + lab + "/v1":            "site r." + lab + "/v1",
		"https://r." + lab + ":8443/v1":       "site r." + lab + ":8443/v1", // sites make links from this
		"https://r." + lab + "/files/x":       "site r." + lab + "/files/x",
		"https://r." + lab + "/.rodeo/auth":   "player r." + lab + "/.rodeo/auth",
		"https://" + lab + "/enter?t=x":       "player " + lab + "/enter",
		"https://r." + lab + "/.rodeo/auth/x": "site r." + lab + "/.rodeo/auth/x",
	} {
		if status, body, _ := get(address, in...); status != 200 || body != want {
			t.Errorf("%s: %d %q", address, status, body)
		}
	}
	// Whoever is not signed in gets the player's answer, and cannot pose as another.
	for address, want := range map[string]string{
		"https://" + lab + "/":              "no " + lab + "/ 127.0.0.1",
		"https://" + lab + "/terminal":      "no " + lab + "/terminal 127.0.0.1",
		"https://" + lab + "/files/x?a=b":   "no " + lab + "/files/x?a=b 127.0.0.1",
		"https://r." + lab + "/enter":       "no r." + lab + "/enter 127.0.0.1",
		"https://r." + lab + "//.rodeo/a/b": "no r." + lab + "//.rodeo/a/b 127.0.0.1",
	} {
		status, body, _ := get(address, "X-Forwarded-Host", "other", "X-Forwarded-Uri", "/enter", "X-Forwarded-For", "6.6.6.6")
		if status != 401 || body != want {
			t.Errorf("%s, not signed in: %d %q", address, status, body)
		}
	}
	if status, body, _ := get("https://" + lab + "/enter"); status != 200 || body != "player "+lab+"/enter" {
		t.Error("the lab link asks for a login", status, body)
	}
	h := "https://h." + lab
	for to, want := range map[string]string{
		"https://harbor.lan/a?b=1": h + "/a?b=1", "http://harbor.lan:8080": h, "/a": "/a",
		"https://harbor.lan.example/": "https://harbor.lan.example/", "https://sso.example/?back=https://harbor.lan/": "https://sso.example/?back=https://harbor.lan/",
	} {
		_, body, header := get(h+"/?to="+url.QueryEscape(to), append(in, "Origin", h, "Referer", h+"/x?y")...)
		if body != "harbor.lan harbor.lan h."+lab+" https://harbor.lan https://harbor.lan/x?y" {
			t.Errorf("a site with a name of its own gets %q", body)
		}
		if header.Get("Location") != want || header.Get("Set-Cookie") != "S=1; Path=/; Secure" {
			t.Errorf("%s leads to %q with cookie %q", to, header.Get("Location"), header.Get("Set-Cookie"))
		}
	}
	if _, body, _ := get(h+"/", append(in, "Origin", h+".evil.example")...); !strings.Contains(body, h+".evil.example") {
		t.Errorf("another site passes for this one: %q", body)
	}
	if status, body, _ := get("https://other.example/", in...); status == 200 && body != "" {
		t.Error("a name that is not the lab's:", body)
	}

	// Only the player may have a site in a frame, whatever the site says.
	ours := "frame-ancestors https://" + lab
	for csp, want := range map[string][]string{
		"": {ours},
		"frame-ancestors https://*.instruqt.com;":                                {";", ours},
		"default-src 'self'; Frame-Ancestors 'none'; img-src *":                  {"default-src 'self';; img-src *", ours},
		"img-src *, frame-ancestors 'self' https://a.example, script-src 'self'": {"img-src *,, script-src 'self'", ours},
		"report-uri /frame-ancestors/x":                                          {"report-uri /frame-ancestors/x", ours},
	} {
		_, _, h := get("https://r."+lab+"/?csp="+url.QueryEscape(csp), in...)
		got := slices.DeleteFunc(h.Values("Content-Security-Policy"), func(v string) bool { return v == "" })
		if h.Get("X-Frame-Options") != "" || !slices.Equal(got, want) {
			t.Errorf("%q becomes %q, with X-Frame-Options %q", csp, got, h.Get("X-Frame-Options"))
		}
	}

	// With a certificate it is given.
	if err := Stop(); err != nil {
		t.Fatal(err)
	}
	given := "given-" + lab
	cfg.Front.PublicPort = 8443
	cfg.PublicName, cfg.Sites = given, map[string]config.Site{"443": {Host: "r." + given, Upstream: site.URL}}
	cfg.Front.Certificate, cfg.Front.Key, _ = certificate(t, given)
	if err := Start(cfg); err == nil || !strings.Contains(err.Error(), "r."+given) {
		t.Error("a certificate that misses a name:", err)
	}
	cfg.Front.Certificate, cfg.Front.Key, pool = certificate(t, given, "*."+given)
	if err := Start(cfg); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{given, "r." + given} {
		if status, body, _ := get("https://"+name+"/", in...); status != 200 {
			t.Errorf("%s with the certificate given: %d %s", name, status, body)
		}
	}
	if _, _, h := get("https://r."+given+"/", in...); !slices.Contains(h.Values("Content-Security-Policy"), "frame-ancestors https://"+given+":8443") {
		t.Error("the player on its own port cannot show the site:", h)
	}

	cfg.AuthFile = ""
	if err := Start(cfg); err == nil {
		t.Error("opens without a login")
	}
}
