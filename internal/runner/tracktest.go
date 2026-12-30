package runner

import (
	"errors"
	"io/fs"
	"os"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/config"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/track"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/vars"
)

// ForTest is a runner beside the student's, with its files in dir. It finds the
// lab as the student's has it: the variables, and where the track's setup ran.
func ForTest(c *config.Config, dir string) (*Runner, error) {
	student, err := New(c, c.StateDir)
	if err != nil {
		return nil, err
	}
	r, err := New(c, dir)
	if err != nil {
		return nil, err
	}
	r.state.Prepared = student.state.Prepared
	r.state.SetUp = map[string]map[string]outcome{r.whole.Dir: student.state.SetUp[r.whole.Dir]}
	values, err := os.ReadFile(student.varsFile)
	if errors.Is(err, fs.ErrNotExist) {
		values, err = []byte("{}"), nil
	}
	if err != nil {
		return nil, err
	}
	return r, vars.WriteFile(r.varsFile, values)
}

// ChapterTest is what a track test found in one chapter.
type ChapterTest struct {
	Chapter    string
	Setup      Run
	FirstCheck Run // before the solve
	Solve      Run
	FinalCheck Run
	Cleanup    Run
	Expect     string // of the first check: "pass", "fail" or "any"
}

// FirstCheckOK reports whether the check before the solve did what it must. One
// that passes before the work is done tests nothing.
func (t *ChapterTest) FirstCheckOK() bool {
	return len(t.FirstCheck) == 0 || t.Expect == "any" || t.FirstCheck.OK() == (t.Expect == "pass")
}

// OK reports whether the chapter works.
func (t *ChapterTest) OK() bool {
	return t.Setup.OK() && t.Solve.OK() && t.FinalCheck.OK() && t.FirstCheckOK()
}

// Test runs every chapter's setup, check, solve, check and cleanup, and reports
// each chapter as it is done. Chapters that expect does not name are not judged
// on their first check. Where the track's own setup did not run yet, it comes
// first, and its cleanup last.
func (r *Runner) Test(expect map[string]string, keepGoing bool, report func(*ChapterTest)) (bool, error) {
	if r.state.Prepared || !r.whole.Has(track.Setup) && !r.whole.Has(track.Cleanup) {
		return r.testChapters(expect, keepGoing, report)
	}
	whole := &ChapterTest{Chapter: r.whole.Dir, Expect: "any"}
	var err error
	if whole.Setup, err = r.setup(WholeTrack); err != nil {
		return false, err
	}
	all := whole.Setup.OK()
	if all || keepGoing {
		ok, err := r.testChapters(expect, keepGoing, report)
		if err != nil {
			return false, err
		}
		all = all && ok
	}
	if whole.Cleanup, err = r.Cleanup(); err != nil {
		return false, err
	}
	report(whole)
	return all, nil
}

func (r *Runner) testChapters(expect map[string]string, keepGoing bool, report func(*ChapterTest)) (bool, error) {
	all := true
	for i := range r.Chapters {
		c := &r.Chapters[i]
		t := &ChapterTest{Chapter: c.Dir, Expect: "any"}
		if want, ok := expect[c.Dir]; ok {
			t.Expect = want
		}
		steps := []struct {
			kind track.Kind
			into *Run
		}{{track.Setup, &t.Setup}, {track.Check, &t.FirstCheck}, {track.Solve, &t.Solve}, {track.Check, &t.FinalCheck}, {track.Cleanup, &t.Cleanup}}
		solvable := c.Has(track.Check) && c.Has(track.Solve)
		for _, step := range steps {
			if !solvable && (step.kind == track.Check || step.kind == track.Solve) {
				continue
			}
			var err error
			if *step.into, err = r.scripts(i, step.kind); err != nil {
				return false, err
			}
		}
		report(t)
		if !t.OK() {
			all = false
			if !keepGoing {
				break
			}
		}
	}
	return all, nil
}
