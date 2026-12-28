// Package auth says who may open the lab: one access token, then signed cookies.
//
// A lab has one student. Whoever opens https://<player>/enter?t=<token> gets a
// cookie for the player's name. The products have names of their own and cannot
// share that cookie without putting it on the parent domain, where every other
// lab would receive it. They get their own through a hop: no cookie on a
// product's name, off to the player's /auth/hop, back to the product's
// /.rodeo/auth with a ticket that lasts a minute, and a cookie in return.
//
// Cookies and tickets are an HMAC-SHA256 over kind, host and expiry with the
// lab's secret, so one from another lab or another name is worthless.
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Cookie is the name of the sign-in cookie on every host.
const Cookie = "rodeo_player"

// Lifetimes.
const (
	Session = 24 * time.Hour
	ticket  = time.Minute
)

// Auth holds one lab's secret and link token.
type Auth struct {
	secret []byte
	token  string
}

// New makes an Auth from its parts.
func New(secret []byte, token string) (*Auth, error) {
	if len(secret) < 32 || token == "" {
		return nil, errors.New("the secret needs at least 32 bytes, and the token cannot be empty")
	}
	return &Auth{secret, token}, nil
}

// Load reads {"secret": hex, "token": text}, which the installer wrote.
func Load(path string) (*Auth, error) {
	raw, err := os.ReadFile(filepath.Clean(path))
	if err != nil {
		return nil, err
	}
	var file struct{ Secret, Token string }
	if err := json.Unmarshal(raw, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	secret, err := hex.DecodeString(file.Secret)
	if err != nil {
		return nil, fmt.Errorf("%s: the secret is not hexadecimal", path)
	}
	a, err := New(secret, file.Token)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return a, nil
}

// TokenOK reports whether candidate is the link's token.
func (a *Auth) TokenOK(candidate string) bool {
	return subtle.ConstantTimeCompare([]byte(candidate), []byte(a.token)) == 1
}

func (a *Auth) sign(kind, host string, expires int64) string {
	mac := hmac.New(sha256.New, a.secret)
	fmt.Fprintf(mac, "%s|%s|%d", kind, host, expires)
	return fmt.Sprintf("%d.%x", expires, mac.Sum(nil))
}

func (a *Auth) verify(kind, host, value string, now time.Time) bool {
	head, _, _ := strings.Cut(value, ".")
	expires, err := strconv.ParseInt(head, 10, 64)
	if err != nil || expires < now.Unix() {
		return false
	}
	return hmac.Equal([]byte(a.sign(kind, host, expires)), []byte(value))
}

// NewCookie signs a cookie value for host.
func (a *Auth) NewCookie(host string, now time.Time) string {
	return a.sign("cookie", host, now.Add(Session).Unix())
}

// CookieOK verifies a cookie value for host.
func (a *Auth) CookieOK(host, value string, now time.Time) bool {
	return a.verify("cookie", host, value, now)
}

// NewTicket signs a ticket that host trades for a cookie.
func (a *Auth) NewTicket(host string, now time.Time) string {
	return a.sign("ticket", host, now.Add(ticket).Unix())
}

// TicketOK verifies a ticket for host.
func (a *Auth) TicketOK(host, value string, now time.Time) bool {
	return a.verify("ticket", host, value, now)
}
