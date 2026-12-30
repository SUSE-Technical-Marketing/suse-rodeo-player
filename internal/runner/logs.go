package runner

import (
	"slices"
	"time"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/track"
)

// Log is what a script said the last time it ran, also while it runs. It is for
// whoever finds out why a script fails, never for a student: scripts print
// passwords. It is in memory only, so a restart of the player forgets it.
type Log struct {
	Chapter int
	Kind    track.Kind
	Machine string
	Started time.Time

	r      *Runner // its mu guards what follows
	output *tail
	script *Script // nil while it runs
	err    error   // it could not run
}

// openLog starts the log of a script, in place of the one of its last run.
func (r *Runner) openLog(chapter int, kind track.Kind, machine string) *Log {
	l := &Log{Chapter: chapter, Kind: kind, Machine: machine, Started: time.Now(), r: r, output: &tail{max: r.maxOutput}}
	r.mu.Lock()
	defer r.mu.Unlock()
	r.logs = append(slices.DeleteFunc(r.logs, func(o *Log) bool {
		return o.Chapter == chapter && o.Kind == kind && o.Machine == machine
	}), l)
	return l
}

func (l *Log) close(s *Script, err error) {
	l.r.mu.Lock()
	defer l.r.mu.Unlock()
	l.script, l.err = s, err
}

// Logs are those of the scripts that ran, the last one last.
func (r *Runner) Logs() []*Log {
	r.mu.Lock()
	defer r.mu.Unlock()
	return slices.Clone(r.logs)
}

// End is how the script ended: nil and nil while it runs.
func (l *Log) End() (*Script, error) {
	l.r.mu.Lock()
	defer l.r.mu.Unlock()
	return l.script, l.err
}

// Text is what the script said so far.
func (l *Log) Text() string {
	switch s, err := l.End(); {
	case s != nil:
		return s.Output
	case err != nil:
		return l.output.String() + "\n[rodeo player] " + err.Error() + "\n"
	}
	return l.output.String()
}
