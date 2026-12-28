package auth

import (
	"sync"
	"time"
)

// Limiter counts wrong lab links per source address in a sliding window.
//
// The token is far too long to guess, so this is not what keeps a lab safe: it
// stops a bot that hammers the sign-in from loading the lab host.
type Limiter struct {
	limit      int
	window     time.Duration
	maxSources int

	mu    sync.Mutex
	fails map[string][]time.Time
}

// NewLimiter blocks a source after limit failures within window, and
// remembers at most maxSources addresses.
func NewLimiter(limit int, window time.Duration, maxSources int) *Limiter {
	return &Limiter{limit: limit, window: window, maxSources: maxSources, fails: map[string][]time.Time{}}
}

// recent drops what is older than the window.
func (l *Limiter) recent(source string, now time.Time) []time.Time {
	var kept []time.Time
	for _, t := range l.fails[source] {
		if now.Sub(t) < l.window {
			kept = append(kept, t)
		}
	}
	if kept == nil {
		delete(l.fails, source)
	} else {
		l.fails[source] = kept
	}
	return kept
}

// Blocked reports whether source must wait.
func (l *Limiter) Blocked(source string, now time.Time) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return len(l.recent(source, now)) >= l.limit
}

// Failed records a wrong link.
func (l *Limiter) Failed(source string, now time.Time) {
	l.mu.Lock()
	defer l.mu.Unlock()
	recent := l.recent(source, now)
	if recent == nil && len(l.fails) >= l.maxSources {
		l.makeRoom(now)
	}
	l.fails[source] = append(recent, now)
}

// makeRoom drops expired sources, or else the one that has been quiet longest.
func (l *Limiter) makeRoom(now time.Time) {
	var stalest string
	var last time.Time
	for source := range l.fails {
		if recent := l.recent(source, now); recent != nil {
			if t := recent[len(recent)-1]; stalest == "" || t.Before(last) {
				stalest, last = source, t
			}
		}
	}
	if len(l.fails) >= l.maxSources {
		delete(l.fails, stalest)
	}
}

// Cleared forgets source: it had the right link.
func (l *Limiter) Cleared(source string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.fails, source)
}
