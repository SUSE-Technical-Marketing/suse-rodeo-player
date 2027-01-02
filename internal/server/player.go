package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"math"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/config"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/files"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/runner"
	"github.com/SUSE-Technical-Marketing/suse-rodeo-player/internal/track"
)

// player is the lab as the page sees it: the runner, the one move that may be
// under way, and how the last one ended.
type player struct {
	cfg          *config.Config
	runner       *runner.Runner
	health       *health
	translations *translations

	mu      sync.Mutex
	busy    string // the move under way
	started time.Time
	last    *moveView
	// The runner's position as the page may see it. A move changes the runner's
	// own as it goes, and says when that is news: see runner.Changed.
	pos runner.Position
}

func newPlayer(cfg *config.Config) (*player, error) {
	r, err := runner.New(cfg, cfg.StateDir)
	if err != nil {
		return nil, err
	}
	if whole, err := track.LoadScripts(cfg.TrackDir); err == nil && len(whole.Scripts) > 0 && !cfg.TrackScripts {
		slog.Warn("the track's own scripts do not run here, see track_scripts in the configuration")
	}
	if err := r.Keep(); err != nil { // or a restart would look like another lab
		return nil, err
	}
	p := &player{cfg: cfg, runner: r, pos: r.Position(), translations: loadTranslations(cfg.TrackDir, r.Chapters)}
	p.health = &health{player: p, probe: probe}
	r.Changed = func() {
		pos := r.Position()
		p.mu.Lock()
		defer p.mu.Unlock()
		p.pos = pos
	}
	return p, nil
}

// begin starts the track's own setup, so that the lab is ready when the student
// comes. Not once more by itself: where it failed, or was cut off, someone has
// to look first.
func (p *player) begin() {
	if !p.runner.Untouched() {
		return
	}
	if err := p.start("prepare", 0, nil); err != nil {
		slog.Error("the lab's setup does not start", "error", err)
	}
}

// What the page gets. Of scripts it only sees a check's output: the others
// print passwords.
type (
	stateView struct {
		Lab         string           `json:"lab"`
		Title       string           `json:"title"`
		Language    string           `json:"language"`  // of what follows
		Languages   []string         `json:"languages"` // to choose from; none when there is one
		Chapters    []chapterSummary `json:"chapters"`
		Current     int              `json:"current"`
		Entered     bool             `json:"entered"`
		Completed   []int            `json:"completed"`
		Skipped     []int            `json:"skipped"`
		Readable    int              `json:"readable"`
		Busy        *string          `json:"busy"`
		BusySeconds int              `json:"busy_seconds"`
		BusyScript  *runner.Running  `json:"busy_script"`
		Last        *moveView        `json:"last"`
		Tabs        []tabView        `json:"tabs"`
		GuideURL    string           `json:"guide_url"`
		Credentials bool             `json:"credentials"`
		// Prepared is whether the track's own setup is done, or there is none.
		Prepared bool           `json:"prepared"`
		Machines []machineSetup `json:"machines"` // where it runs
		// Setup is that of the current chapter: waiting, running, done or failed.
		Setup        string `json:"setup"`
		Troubleshoot bool   `json:"troubleshoot"`
	}
	machineSetup struct {
		Name  string `json:"name"`
		Setup string `json:"setup"` // as above
	}
	chapterSummary struct {
		Index      int    `json:"index"`
		Title      string `json:"title"`
		Check      bool   `json:"check"`
		Number     *int   `json:"number"`
		Name       string `json:"name"`
		Difficulty string `json:"difficulty"`
	}
	chapterView struct {
		chapterSummary
		Body   string    `json:"body"`
		Tabs   []tabView `json:"tabs"`
		Teaser string    `json:"teaser"`
		// Language is not the one asked for when this chapter is not translated.
		Language string `json:"language"`
		track.Outline
	}
	tabView struct {
		Index int    `json:"index"`
		Title string `json:"title"`
		Type  string `json:"type"`
		URL   string `json:"url"` // "" = this lab has no such page
		// NewWindow is for a page that does not work inside this one.
		NewWindow bool `json:"new_window,omitempty"`
	}
	moveView struct {
		Action   string       `json:"action"`
		OK       bool         `json:"ok"`
		Message  string       `json:"message"`
		Scripts  []scriptView `json:"scripts"`
		Finished float64      `json:"finished"`
	}
	scriptView struct {
		Kind     track.Kind `json:"kind"`
		Machine  string     `json:"machine"` // "" = the lab host
		Exit     int        `json:"exit"`
		TimedOut bool       `json:"timed_out"`
		Seconds  float64    `json:"seconds"`
		Output   *string    `json:"output,omitempty"`
	}
)

var (
	errBusy    = errors.New("a step is already running")
	errNoTrack = errors.New("this lab has no chapters")
)

// start begins a move in the background. shown is the chapter the page showed
// when the student pressed the button: a browser tab left behind on an older
// chapter must not complete one the student never opened there.
func (p *player) start(action string, target int, shown *int) error {
	if len(p.runner.Chapters) == 0 {
		return errNoTrack
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.busy != "" {
		return errBusy
	}
	if shown != nil && *shown != p.pos.Current {
		return fmt.Errorf("your lab is on chapter %d now", p.pos.Current+1)
	}
	p.busy, p.started = action, time.Now()
	go p.move(action, target)
	return nil
}

func (p *player) move(action string, target int) {
	var m *runner.Move
	var err error
	switch action {
	case "prepare":
		m, err = p.runner.Prepare()
	case "enter":
		m, err = p.runner.Enter()
	case "check":
		m, err = p.runner.Check()
	case "next":
		m, err = p.runner.Next()
	case "skip":
		m, err = p.runner.Skip(target)
	}
	view := &moveView{Action: action, Scripts: []scriptView{}, Finished: float64(time.Now().UnixMilli()) / 1000}
	var refused runner.RefusedError
	switch {
	case errors.As(err, &refused):
		view.Message = refused.Error()
	case err != nil:
		slog.Error("a move failed", "action", action, "error", err)
		view.Message = "internal error; the lab's log says more"
	default:
		view.OK, view.Message = m.OK, m.Message
		for _, s := range m.Scripts {
			v := scriptView{Kind: s.Kind, Machine: p.elsewhere(s.Machine), Exit: s.Exit, TimedOut: s.TimedOut, Seconds: math.Round(s.Took.Seconds()*10) / 10}
			if s.Kind == track.Check {
				v.Output = &s.Output
			}
			view.Scripts = append(view.Scripts, v)
		}
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	p.last, p.pos, p.busy = view, p.runner.Position(), ""
}

// now is one consistent look at the lab.
func (p *player) now() (pos runner.Position, busy string, started time.Time, last *moveView) {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.pos, p.busy, p.started, p.last
}

// readable is the last chapter the student may read: no reading ahead.
func readable(pos runner.Position) int {
	return slices.Max(append([]int{pos.Current}, pos.Completed...))
}

func (p *player) state(lang string) stateView {
	pos, busy, started, last := p.now()
	v := stateView{
		Lab: pos.Lab, Title: p.cfg.Title, Language: lang, Languages: p.translations.codes, Chapters: []chapterSummary{}, Current: pos.Current, Entered: pos.Entered,
		Completed: notNil(pos.Completed), Skipped: notNil(pos.Skipped), Readable: readable(pos), Last: last,
		Tabs: p.tabs(pos.Current), GuideURL: p.cfg.GuideURL, Credentials: len(p.credentials()) > 0,
		Prepared: pos.Prepared, Machines: []machineSetup{}, Setup: chapterSetup(pos, busy), Troubleshoot: p.cfg.Troubleshoot,
	}
	for _, m := range pos.Machines {
		v.Machines = append(v.Machines, machineSetup{m.Name, setupOf(m, busy)})
	}
	chapters := p.chapters(lang)
	for i := range chapters {
		v.Chapters = append(v.Chapters, summary(&chapters[i]))
	}
	if busy != "" {
		v.Busy = &busy
		v.BusySeconds = int(math.Round(time.Since(started).Seconds()))
		// A passed check runs the next chapter's setup in the same move, and
		// the page must not say "checking" all through it.
		v.BusyScript = p.runner.Running()
	}
	return v
}

// How far a setup is.
const (
	waiting = "waiting"
	working = "running"
	done    = "done"
	failed  = "failed"
)

func chapterSetup(pos runner.Position, busy string) string {
	switch {
	case pos.Entered:
		return done
	case busy != "" && pos.Prepared:
		return working
	case pos.Stuck:
		return failed
	}
	return waiting
}

func setupOf(m runner.MachineSetup, busy string) string {
	switch {
	case m.Done:
		return done
	case m.Started && busy != "":
		return working
	case m.Started || m.Failed:
		return failed
	}
	return waiting
}

func notNil(s []int) []int { return append([]int{}, s...) }

func summary(c *track.Chapter) chapterSummary {
	number, name := track.ChapterName(c.Title)
	return chapterSummary{c.Index, track.PlainText(c.Title), c.Has(track.Check), number, name, c.Difficulty}
}

var errNoChapter = errors.New("chapter not available")

func (p *player) chapter(index int, lang string) (*chapterView, error) {
	pos, _, _, _ := p.now()
	if index < 0 || index > readable(pos) || index >= len(p.runner.Chapters) {
		return nil, errNoChapter
	}
	c := &p.chapters(lang)[index]
	body, err := p.runner.Render(c)
	if err != nil {
		return nil, err
	}
	tabs := p.tabs(index)
	for i, t := range c.Tabs {
		tabs[i].Title = t.Title
	}
	return &chapterView{summary(c), body, tabs, track.PlainText(c.Teaser), c.Language, track.NewOutline(body)}, nil
}

// labTabs are a chapter's tabs, or the lab's own where it names none.
func (p *player) labTabs(chapter int) []track.Tab {
	if chapter < len(p.runner.Chapters) && len(p.runner.Chapters[chapter].Tabs) > 0 {
		return p.runner.Chapters[chapter].Tabs
	}
	tabs := make([]track.Tab, len(p.cfg.LabTabs))
	for i, t := range p.cfg.LabTabs {
		if t.Type == "" {
			t.Type = "service"
		}
		tabs[i] = track.Tab{Title: t.Title, Type: t.Type, Hostname: t.Hostname, Port: t.Port, Path: t.Path, Cmd: t.Cmd}
	}
	return tabs
}

func (p *player) tabs(chapter int) []tabView {
	out := []tabView{}
	shells := map[string]int{}
	for i, t := range p.labTabs(chapter) {
		address := p.tabURL(t)
		if t.Type == "terminal" && address != "" {
			// The page has one shell per address, which it keeps from chapter to
			// chapter. A second terminal on the same machine is another one.
			if shells[address]++; shells[address] > 1 {
				address = withQuery(address, "shell", strconv.Itoa(shells[address]))
			}
		}
		out = append(out, tabView{i, t.Title, t.Type, address, t.NewWindow})
	}
	return out
}

// A path to add to a product's address: absolute, without a host or quotes.
var tabPath = regexp.MustCompile(`^/[A-Za-z0-9._~%/?=&+-]*$`)

// elsewhere is the machine's name, or "" for the lab host.
func (p *player) elsewhere(hostname string) string {
	if p.cfg.Local(hostname) {
		return ""
	}
	return hostname
}

func withQuery(address, key, value string) string {
	mark := "?"
	if strings.Contains(address, "?") {
		mark = "&"
	}
	return address + mark + key + "=" + url.QueryEscape(value)
}

func (p *player) tabURL(t track.Tab) string {
	student := p.cfg.Machines[t.Hostname].Student // "" = the lab host
	switch {
	case t.Type == "terminal" && p.cfg.TerminalURL != "" && p.givesRoot(t.Hostname):
		return rootURL(t)
	case t.Type == "terminal" && p.cfg.TerminalURL != "" && student != "":
		return withQuery(p.cfg.TerminalURL, "machine", student)
	case t.Type == "terminal":
		return p.cfg.TerminalURL
	case t.URL != "":
		return t.URL
	case (t.Type == "service" || t.Type == "website" || t.Type == "browser") && t.Port != nil:
		address := p.cfg.TabURL(t.Hostname, strconv.Itoa(*t.Port))
		if address != "" && t.Path != "/" && tabPath.MatchString(t.Path) && !strings.HasPrefix(t.Path, "//") {
			return strings.TrimRight(address, "/") + t.Path
		}
		return address
	case t.Type == "code" && p.cfg.FilesURL != "":
		path := editorPath(t)
		if p.givesRoot(t.Hostname) {
			return filesPath + "?" + url.Values{"machine": {t.Hostname}, "root": {path}}.Encode()
		}
		if folder, err := files.NewFolder(student, path); err == nil {
			return p.cfg.FilesURL + "?" + folder.Query()
		}
	}
	return ""
}

// credentials are what the student logs in to the products with: those that the
// installer knew, then those that the track's scripts made up.
func (p *player) credentials() []runner.Credential {
	list := []runner.Credential{}
	if p.cfg.CredentialsFile != "" {
		raw, err := os.ReadFile(p.cfg.CredentialsFile)
		if err == nil {
			err = json.Unmarshal(raw, &list)
		}
		if err != nil {
			slog.Warn("no credentials to show", "error", err)
			list = []runner.Credential{}
		}
	}
	set, err := p.runner.Credentials()
	if err != nil {
		slog.Warn("no credentials from variables to show", "error", err)
	}
	return append(list, set...)
}
