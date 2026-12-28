package runner

import "github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/track"

// ChapterTest is what a track test found in one chapter.
type ChapterTest struct {
	Chapter    string
	Setup      *Script
	FirstCheck *Script // before the solve
	Solve      *Script
	FinalCheck *Script
	Cleanup    *Script
	Expect     string // of the first check: "pass", "fail" or "any"
}

// FirstCheckOK reports whether the check before the solve did what it must. One
// that passes before the work is done tests nothing.
func (t *ChapterTest) FirstCheckOK() bool {
	return t.FirstCheck == nil || t.Expect == "any" || t.FirstCheck.OK() == (t.Expect == "pass")
}

// OK reports whether the chapter works.
func (t *ChapterTest) OK() bool {
	return t.Setup.OK() && t.Solve.OK() && t.FinalCheck.OK() && t.FirstCheckOK()
}

// Test runs every chapter's setup, check, solve, check and cleanup, and reports
// each chapter as it is done. Chapters that expect does not name are not judged
// on their first check.
func (r *Runner) Test(expect map[string]string, keepGoing bool, report func(*ChapterTest)) (bool, error) {
	all := true
	for i := range r.Chapters {
		c := &r.Chapters[i]
		t := &ChapterTest{Chapter: c.Dir, Expect: "any"}
		if want, ok := expect[c.Dir]; ok {
			t.Expect = want
		}
		steps := []struct {
			kind track.Kind
			into **Script
		}{{track.Setup, &t.Setup}, {track.Check, &t.FirstCheck}, {track.Solve, &t.Solve}, {track.Check, &t.FinalCheck}, {track.Cleanup, &t.Cleanup}}
		solvable := c.Has(track.Check) && c.Has(track.Solve)
		for _, step := range steps {
			if !solvable && (step.kind == track.Check || step.kind == track.Solve) {
				continue
			}
			var err error
			if *step.into, err = r.script(i, step.kind); err != nil {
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
