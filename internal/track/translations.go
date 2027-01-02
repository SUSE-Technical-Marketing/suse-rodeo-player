package track

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
)

// Original is the language of the texts beside the scripts.
const Original = "en"

// TranslationsDir has a folder per other language, such as languages/pt-br, with
// the texts of the chapters under the same names: 01-one/assignment.md.
const TranslationsDir = "languages"

// Translation is the whole track in another language. A chapter that has no
// good text in it is the original one.
type Translation struct {
	Language string
	Chapters []Chapter
}

var languageCode = regexp.MustCompile(`^[a-z]{2,3}(-[a-z0-9]{2,8})*$`)

// LoadTranslations reads the track's other languages. A translation only brings
// texts: what it lacks or has wrong is returned as problems, and is no reason to
// have no lab.
func LoadTranslations(dir string, original []Chapter) (all []Translation, problems []error) {
	dir = filepath.Join(dir, TranslationsDir)
	entries, err := os.ReadDir(dir)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, []error{err}
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		if !languageCode.MatchString(e.Name()) || e.Name() == Original {
			problems = append(problems, fmt.Errorf("%s: not the code of another language, such as es or pt-br", filepath.Join(dir, e.Name())))
			continue
		}
		t := Translation{Language: e.Name(), Chapters: slices.Clone(original)}
		translated := 0
		for i := range t.Chapters {
			c := &t.Chapters[i]
			text := filepath.Join(dir, e.Name(), c.Dir, "assignment.md")
			if err := c.translate(text, t.Language); err != nil {
				problems = append(problems, fmt.Errorf("this chapter stays in the original language: %s: %w", text, err))
				continue
			}
			translated++
		}
		if translated > 0 {
			all = append(all, t)
		}
	}
	return all, problems
}

// translate gives the chapter the words of the text at path. The rest stays the
// original's: a tab may not lead to another machine in another language.
func (c *Chapter) translate(path, language string) error {
	t, err := loadChapter(path)
	if err != nil {
		return err
	}
	// The text's buttons open a tab by its place, and the page keeps what the
	// student ticked off by the step's.
	if !slices.EqualFunc(c.Tabs, t.Tabs, func(a, b Tab) bool { return a.Type == b.Type }) {
		return errors.New("its tabs are not those of the original")
	}
	if want, got := steps(c.Body), steps(t.Body); want != got {
		return fmt.Errorf("it has %d steps and the original %d", got, want)
	}
	c.Language, c.Body = language, t.Body
	if t.Title != "" {
		c.Title = t.Title
	}
	if t.Teaser != "" {
		c.Teaser = t.Teaser
	}
	c.Tabs = slices.Clone(c.Tabs)
	for i, tab := range t.Tabs {
		if tab.Title != "" {
			c.Tabs[i].Title = tab.Title
		}
	}
	return nil
}

func steps(body string) int { return len(NewOutline(stripRmstorySpans(body)).Steps) }
