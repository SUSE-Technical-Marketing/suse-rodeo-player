package server

import (
	"log/slog"
	"net/http"
	"slices"

	"golang.org/x/text/language"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/track"
)

// translations are the track's other languages, if it has any.
type translations struct {
	codes   []string // of all languages, the original first; none when it is the only one
	texts   map[string][]track.Chapter
	matcher language.Matcher
}

func loadTranslations(dir string, original []track.Chapter) *translations {
	t := &translations{codes: []string{}, texts: map[string][]track.Chapter{}}
	all, problems := track.LoadTranslations(dir, original)
	for _, p := range problems {
		slog.Warn("a translation of the track is not used", "error", p)
	}
	if len(all) == 0 {
		return t
	}
	t.codes = append(t.codes, track.Original)
	tags := []language.Tag{language.Make(track.Original)}
	for _, other := range all {
		t.codes = append(t.codes, other.Language)
		t.texts[other.Language] = other.Chapters
		tags = append(tags, language.Make(other.Language))
	}
	t.matcher = language.NewMatcher(tags)
	return t
}

// pick is the language for a request: what the student chose, or else the one
// of those that the browser asks for.
func (t *translations) pick(r *http.Request) string {
	if t.matcher == nil {
		return track.Original
	}
	if chosen := r.URL.Query().Get("language"); slices.Contains(t.codes, chosen) {
		return chosen
	}
	wanted, _, err := language.ParseAcceptLanguage(r.Header.Get("Accept-Language"))
	if err != nil {
		return track.Original
	}
	if _, i, sure := t.matcher.Match(wanted...); sure >= language.High {
		return t.codes[i]
	}
	return track.Original
}

// chapters are the track's in that language.
func (p *player) chapters(lang string) []track.Chapter {
	if texts, ok := p.translations.texts[lang]; ok {
		return texts
	}
	return p.runner.Chapters
}
