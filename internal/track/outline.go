package track

import (
	"html"
	"regexp"
	"strings"
	"time"
	"unicode"

	"github.com/dlclark/regexp2"
)

// A chapter's outline: its sections and the steps a student works through.
//
// Authors already split a chapter with top-level headings (a line over =====,
// or "# Title"). These rules read that as it is, for any track:
//
//   - the first section, when its heading is "Chapter N: Name": the cover
//   - "... credentials": pinned at the top of the guide
//   - "Task N: ..." and "Step N: ...": one step each
//   - "Bonus ..." and "... (optional)": an optional step
//   - "Why ...", "More information": the wrap-up
//   - anything else: a plain section, in reading order
//
// Translated tracks keep the structure under translated headings, so the rules
// know the words of the Chinese, Japanese, Italian, Portuguese and Spanish ones.

// Outline is a chapter's sections and the steps made of them.
type Outline struct {
	Sections []Section `json:"sections"`
	Steps    []Step    `json:"steps"`
}

// Section is one top-level heading and the text under it.
type Section struct {
	Kind     string `json:"kind"`   // cover, credentials, task, optional, why, more or section
	Title    string `json:"title"`  // the heading without leading symbols
	Name     string `json:"name"`   // what the student reads in the list of steps
	Number   *int   `json:"number"` // "Task 2" gives 2
	Markdown string `json:"markdown"`
}

// Step is what the student ticks off: a task with the sections leading up to it.
type Step struct {
	Kind     string `json:"kind"`
	Name     string `json:"name"`
	Number   *int   `json:"number"`
	Sections []int  `json:"sections"`
}

// Go's own regexp has no lookaround, and its \b and \w know ASCII only, where
// "perché" must end at a word boundary. regexp2 has both; the time limit keeps
// a hostile heading from holding up the page.
func words(pattern string) *regexp2.Regexp {
	re := regexp2.MustCompile(pattern, regexp2.IgnoreCase)
	re.MatchTimeout = time.Second
	return re
}

const (
	sep = `[:：.\-–—]`
	// What makes a step optional, inside a trailing parenthesis. A Latin word
	// must open it or be a whole item of it, so "(TLS optional)" stays a task.
	// 任意 alone means optional, but "(名前は任意)" is "any name".
	latinOptional = `(?:optional|facoltativ[oaie]|opzional[ei]|opcional(?:es)?)`
	optionalWords = `(?<=[(（])\s*` + latinOptional + `\b` +
		`|(?<=[,，、])\s*` + latinOptional + `\s*(?=[)）,，、])` +
		`|(?<=[(（、，,\s])(?:選做|選用|选做|选用|任意|オプション)(?=[)）、，,\s])`
)

var (
	tag       = regexp.MustCompile(`<[^>]+>`)
	codeFence = regexp.MustCompile("^\\s*(```|~~~)")
	underline = regexp.MustCompile(`^=+\s*$`)
	hashTitle = regexp.MustCompile(`^#\s+(.+?)\s*#*\s*$`)

	chapterTitle    = words(`^(?:chapter|capitolo|cap[ií]tulo)\s+(\d+)\s*` + sep + `\s*(.+)$`)
	chapterTitleCJK = words(`^第\s*(\d+|[〇零一二两兩三四五六七八九十]+)\s*章\s*(?:` + sep + `|、)?\s*(.+)$`)
	numbered        = words(`^(?:task|step|exercise|part` +
		`|attivit[àa]|compito|esercizio|passo|passaggio` + // Italian (passo: Portuguese too)
		`|tarefa|etapa|exerc[ií]cio` + // Portuguese
		`|tarea|paso|ejercicio)` + // Spanish
		`\s+(\d+)\s*` + sep + `?\s*(.*)$`)
	numberedCJK   = words(`^(?:任務|任务|步驟|步骤|練習|练习|タスク|ステップ|課題|演習)\s*(\d+)\s*` + sep + `?\s*(.*)$`)
	optionalParen = words(`\s*[(（][^)）]*(?:` + optionalWords + `)[^)）]*[)）]\s*$`)
	optional      = words(`^(?:(?:esercitazion[ei]|eserciz[io]|exerc[ií]cios?|treinos?|ejercicios?)\s+)?b[oô]nus\b` +
		`|^(?:加碼|加码|ボーナス)` +
		`|[(（][^)）]*(?:` + optionalWords + `)`)
	credentials = words(`\b(?:credentials|credenziali|credenciais|credenciales)\b|登入憑證|登入資訊|登录凭证|認証情報`)
	why         = words(`^¿?(?:why|perch[ée]|por\s+qu[eé]|porqué|porque\s+[ée]\s+que)\b|^(?:為什麼|为什么|なぜ)`)
	more        = words(`^(?:more information|learn more|further reading|resources|references` +
		`|maggiori informazioni|ulteriori informazioni|per saperne di pi[uù]` +
		`|mais informa[çc][õo]es|saiba mais|m[aá]s informaci[oó]n|para saber m[aá]s)\b` +
		`|^(?:更多資訊|更多信息|延伸閱讀|延伸阅读|參考資料|参考|詳細情報)`)
)

func matches(re *regexp2.Regexp, s string) bool {
	ok, err := re.MatchString(s)
	return ok && err == nil
}

// find gives the groups of the first pattern that matches, or nil.
func find(s string, patterns ...*regexp2.Regexp) []string {
	for _, re := range patterns {
		if m, err := re.FindStringMatch(s); err == nil && m != nil {
			var groups []string
			for _, g := range m.Groups() {
				groups = append(groups, g.String())
			}
			return groups
		}
	}
	return nil
}

var cjkDigits = map[rune]int{'〇': 0, '零': 0, '一': 1, '二': 2, '两': 2, '兩': 2, '三': 3, '四': 4, '五': 5, '六': 6, '七': 7, '八': 8, '九': 9}

// number reads 3, ３, 三, 十二 and 二十: Chinese numerals up to 99.
func number(text string) int {
	digits := func(s string) int {
		n := 0
		for _, r := range s {
			d, ok := cjkDigits[r]
			switch {
			case ok:
			case r >= '０' && r <= '９':
				d = int(r - '０')
			default:
				d = int(r - '0')
			}
			if n = n*10 + d; n > 1_000_000 {
				return 0 // not a chapter's number
			}
		}
		return n
	}
	tens, ones, ok := strings.Cut(text, "十")
	if !ok {
		return digits(text)
	}
	if tens == "" {
		return 10 + digits(ones)
	}
	return digits(tens)*10 + digits(ones)
}

// PlainText drops the tags of a title and decodes its entities.
func PlainText(s string) string {
	return strings.TrimSpace(html.UnescapeString(tag.ReplaceAllString(s, "")))
}

// cleanTitle is PlainText without the emoji and punctuation in front.
func cleanTitle(s string) string {
	return strings.TrimSpace(strings.TrimLeftFunc(PlainText(s), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r) && r != '_' && r != '('
	}))
}

// ChapterName reads "Chapter 3: The Flash Crash" as 3 and "The Flash Crash".
// The number is nil for a title of another form.
func ChapterName(title string) (*int, string) {
	t := cleanTitle(title)
	m := find(t, chapterTitle, chapterTitleCJK)
	if m == nil {
		return nil, t
	}
	n := number(m[1])
	return &n, strings.TrimSpace(m[2])
}

type part struct{ heading, body string }

// splitHeadings cuts the text at its top-level headings. What comes before the
// first one is returned apart.
func splitHeadings(markdown string) (string, []part) {
	lines := strings.Split(markdown, "\n")
	var before []string
	var headings []string
	var bodies [][]string
	inCode := false
	for i := 0; i < len(lines); i++ {
		line, heading := lines[i], ""
		switch {
		case codeFence.MatchString(line):
			inCode = !inCode
		case inCode:
		case strings.TrimSpace(line) != "" && i+1 < len(lines) && underline.MatchString(lines[i+1]) &&
			!strings.ContainsAny(strings.TrimSpace(line)[:1], "<|-*>"):
			heading = strings.TrimSpace(line)
			i++ // the ===== line
		default:
			if m := hashTitle.FindStringSubmatch(line); m != nil {
				heading = m[1]
			}
		}
		switch {
		case heading != "":
			headings, bodies = append(headings, heading), append(bodies, nil)
		case headings != nil:
			bodies[len(bodies)-1] = append(bodies[len(bodies)-1], line)
		default:
			before = append(before, line)
		}
	}
	parts := make([]part, len(headings))
	for i, h := range headings {
		parts[i] = part{h, strings.Trim(strings.Join(bodies[i], "\n"), "\n")}
	}
	return strings.Trim(strings.Join(before, "\n"), "\n"), parts
}

// classify says what one heading is.
func classify(title string, first bool) (kind string, num *int, name string) {
	t := cleanTitle(title)
	if first {
		if n, chapter := ChapterName(t); n != nil {
			return "cover", nil, chapter
		}
	}
	if matches(credentials, t) {
		return "credentials", nil, t
	}
	task := find(t, numbered, numberedCJK)
	switch {
	case matches(optional, t):
		name = t
		if task != nil && task[2] != "" {
			name = task[2]
		}
		if short, err := optionalParen.Replace(name, "", -1, -1); err == nil && strings.TrimSpace(short) != "" {
			return "optional", nil, strings.TrimSpace(short)
		}
		return "optional", nil, t
	case task != nil:
		n := number(task[1])
		if name = strings.TrimSpace(task[2]); name == "" {
			name = t
		}
		return "task", &n, name
	case matches(why, t):
		return "why", nil, t
	case matches(more, t):
		return "more", nil, t
	}
	return "section", nil, t
}

// NewOutline reads the outline of a rendered chapter. A chapter without task
// headings is one step.
func NewOutline(markdown string) Outline {
	before, parts := splitHeadings(markdown)
	var o Outline
	for i, p := range parts {
		kind, num, name := classify(p.heading, i == 0)
		o.Sections = append(o.Sections, Section{kind, cleanTitle(p.heading), name, num, p.body})
	}
	if o.Sections == nil {
		o.Sections = []Section{{Kind: "section", Markdown: before}}
	} else if strings.TrimSpace(before) != "" {
		o.Sections[0].Markdown = before + "\n\n" + o.Sections[0].Markdown
	}

	var pending []int // plain sections wait for the step they introduce
	for i, s := range o.Sections {
		switch s.Kind {
		case "section":
			pending = append(pending, i)
		case "task", "optional":
			o.Steps = append(o.Steps, Step{s.Kind, s.Name, s.Number, append(pending, i)})
			pending = nil
		}
	}
	switch {
	case o.Steps == nil:
		one := 1
		if pending == nil {
			pending = []int{len(o.Sections) - 1}
		}
		o.Steps = []Step{{Kind: "task", Number: &one, Sections: pending}}
	case pending != nil:
		last := &o.Steps[len(o.Steps)-1]
		last.Sections = append(last.Sections, pending...)
	}
	return o
}
