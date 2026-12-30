package runner

import (
	"crypto/rand"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/vars"
)

// state is the student's place in the track, as kept in state.json.
type state struct {
	Lab      string   `json:"lab"`      // new for every fresh start
	Prepared bool     `json:"prepared"` // the track's own setup passed
	Chapters []string `json:"chapters"` // folder names; another track starts afresh
	Current  int      `json:"current"`
	Entered  *int     `json:"entered"` // the chapter whose setup passed
	// SetUp has how each chapter's setup went, by folder name and machine; the
	// track's own is there too. One that passed does not run twice.
	SetUp     map[string]map[string]outcome `json:"set_up"`
	Completed []int                         `json:"completed"`
	Skipped   []int                         `json:"skipped"`
}

// outcome of a setup on one machine. "" is one that never ran.
type outcome string

const (
	started outcome = "started" // still, or the player went away meanwhile
	passed  outcome = "passed"
	failed  outcome = "failed"
)

func loadState(path string, chapters []string) (state, error) {
	fresh := state{Lab: rand.Text(), Chapters: chapters, Completed: []int{}, Skipped: []int{}}
	raw, err := os.ReadFile(filepath.Clean(path))
	if errors.Is(err, fs.ErrNotExist) {
		return fresh, nil
	}
	if err != nil {
		return fresh, err
	}
	saved := fresh
	saved.Chapters = nil // a file from before Lab keeps the new one
	if err := json.Unmarshal(raw, &saved); err != nil {
		return fresh, err
	}
	if !slices.Equal(saved.Chapters, chapters) || saved.Current < 0 || saved.Current >= max(1, len(chapters)) {
		return fresh, nil
	}
	return saved, nil
}

func (s *state) save(path string) error {
	raw, err := json.MarshalIndent(s, "", " ")
	if err != nil {
		return err
	}
	return vars.WriteFile(path, raw)
}

func (s *state) entered() bool { return s.Entered != nil && *s.Entered == s.Current }

func (s *state) enter(chapter int) { s.Entered = &chapter }

func (s *state) setUp(dir, machine string, how outcome) {
	if s.SetUp == nil {
		s.SetUp = map[string]map[string]outcome{}
	}
	if s.SetUp[dir] == nil {
		s.SetUp[dir] = map[string]outcome{}
	}
	s.SetUp[dir][machine] = how
}

// stuck reports whether a setup of the chapter needs someone to look at it: it
// failed, or nobody knows how far it got.
func (s *state) stuck(dir string) bool {
	for _, how := range s.SetUp[dir] {
		if how != passed {
			return true
		}
	}
	return false
}

func (s *state) complete(chapter int, skipped bool) {
	if slices.Contains(s.Completed, chapter) {
		return
	}
	s.Completed = append(s.Completed, chapter)
	if skipped {
		s.Skipped = append(s.Skipped, chapter)
	}
}
