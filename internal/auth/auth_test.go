package auth

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"
)

var t0 = time.Unix(1000, 0)

func TestCookiesAreBoundToLabHostAndTime(t *testing.T) {
	a, err := New(bytes.Repeat([]byte("k"), 32), "t")
	if err != nil {
		t.Fatal(err)
	}
	other, _ := New(bytes.Repeat([]byte("x"), 32), "t")
	c := a.NewCookie("hv.lab", t0)
	// What the Python version signed with the same key: browsers stay signed in over the upgrade.
	if c != "87400.8ecf65b281506675d46a06add0e98e22ac1164719d2a98425ba18c4cdf77c0ae" {
		t.Errorf("cookie %q", c)
	}
	soon := t0.Add(time.Second)
	for name, ok := range map[string]bool{
		"itself":       a.CookieOK("hv.lab", c, soon),
		"another name": !a.CookieOK("rancher.lab", c, soon),
		"expired":      !a.CookieOK("hv.lab", c, t0.Add(Session+time.Second)),
		"another lab":  !other.CookieOK("hv.lab", c, soon),
		"not a ticket": !a.TicketOK("hv.lab", c, soon),
		"garbage":      !a.CookieOK("hv.lab", "garbage", soon) && !a.CookieOK("hv.lab", "", soon),
		"longer life":  !a.CookieOK("hv.lab", "9"+c, soon),
		"ticket":       a.TicketOK("hv.lab", a.NewTicket("hv.lab", t0), soon),
		"old ticket":   !a.TicketOK("hv.lab", a.NewTicket("hv.lab", t0), t0.Add(2*time.Minute)),
		"token":        a.TokenOK("t") && !a.TokenOK("") && !a.TokenOK("tt"),
	} {
		if !ok {
			t.Error(name)
		}
	}
}

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "auth.json")
	for body, ok := range map[string]bool{
		fmt.Sprintf(`{"secret": "%064x", "token": "abc"}`, 7): true,
		fmt.Sprintf(`{"secret": "%064x", "token": ""}`, 7):    false,
		`{"secret": "abcd", "token": "abc"}`:                  false,
		`{"secret": "zz", "token": "abc"}`:                    false,
		`{}`:                                                  false,
		``:                                                    false,
	} {
		if err := os.WriteFile(path, []byte(body), 0o600); err != nil {
			t.Fatal(err)
		}
		if _, err := Load(path); (err == nil) != ok {
			t.Errorf("%s gives %v", body, err)
		}
	}
}

func TestLimiter(t *testing.T) {
	at := func(s int) time.Time { return t0.Add(time.Duration(s) * time.Second) }
	l := NewLimiter(3, time.Minute, 2)
	for s := range 3 {
		l.Failed("a", at(s))
	}
	if !l.Blocked("a", at(3)) || l.Blocked("a", at(61)) || l.Blocked("b", at(3)) {
		t.Error("the window")
	}
	l.Failed("b", at(3))
	l.Cleared("b")
	if l.Blocked("b", at(3)) || len(l.fails) != 1 {
		t.Error("cleared")
	}
	for i, source := range []string{"c", "d", "e"} {
		l.Failed(source, at(100+i))
	}
	if _, kept := l.fails["e"]; len(l.fails) != 2 || !kept {
		t.Errorf("memory is not bounded: %v", l.fails)
	}
}
