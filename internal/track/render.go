package track

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

var (
	spanOpen    = regexp.MustCompile(`^<span\b([^>]*)>`)
	rmstoryAttr = regexp.MustCompile(`\blang\s*=|\bhist\s*=|\bno\b`)
	variable    = regexp.MustCompile(`\[\[\s*Instruqt-Var\s+key="([A-Za-z_][A-Za-z0-9_]*)"(?:\s+hostname="([^"\]]*)")?[^\]]*\]\]`)
	// The label ends at the first quote that closes the button, not at the
	// first quote: a real one holds a <span id="...">.
	button = regexp.MustCompile(`\[button\s+label="(.*?)"(?:\s+variant="[^"]*")?\]\(tab-(\d+)\)`)
	// A hosted sandbox address: https://<hostname>.<sandbox>.instruqt.io[:port][/path],
	// the sandbox written out or as the _SANDBOX_ID variable.
	sandboxURL = regexp.MustCompile(`https?://([A-Za-z0-9-]+)\.(?:\[\[\s*Instruqt-Var\s+key="_SANDBOX_ID"[^\]]*\]\]|[A-Za-z0-9-]+)` +
		`\.instruqt\.io(?::(\d+))?(/[^\s"'<>)\]]*)?`)
	escape = strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&#x27;")
)

// Render gives a chapter's text as Markdown for the page: without rmstory's
// tags, with the lab's own addresses, the variables filled in and the tab
// buttons as HTML. value gives a machine's variable, and url the address of its
// port, or "".
func Render(body string, value func(hostname, key string) (string, bool), url func(hostname, port string) string) string {
	body = rewriteSandboxURLs(stripRmstorySpans(body), url)
	return button.ReplaceAllStringFunc(fillVariables(body, value), func(s string) string {
		m := button.FindStringSubmatch(s)
		tab, err := strconv.Atoi(m[2])
		if err != nil {
			return s // no lab has that many tabs
		}
		// The label is the track's own markup, not a script's output.
		return fmt.Sprintf(`<button type="button" class="rodeo-tab-button" data-tab="%d">%s</button>`, tab, m[1])
	})
}

// stripRmstorySpans removes rmstory's tagging spans (lang=, hist=, no) and
// keeps what is in them: Markdown inside a span would show raw. Other spans stay.
func stripRmstorySpans(text string) string {
	var out strings.Builder
	var stripped []bool // per open span
	for text != "" {
		if m := spanOpen.FindStringSubmatch(text); m != nil {
			strip := rmstoryAttr.MatchString(m[1])
			stripped = append(stripped, strip)
			if !strip {
				out.WriteString(m[0])
			}
			text = text[len(m[0]):]
			continue
		}
		if rest, ok := strings.CutPrefix(text, "</span>"); ok {
			strip := false
			if n := len(stripped); n > 0 {
				strip, stripped = stripped[n-1], stripped[:n-1]
			}
			if !strip {
				out.WriteString("</span>")
			}
			text = rest
			continue
		}
		next := strings.IndexByte(text[1:], '<') + 1
		if next == 0 {
			next = len(text)
		}
		out.WriteString(text[:next])
		text = text[next:]
	}
	return out.String()
}

// rewriteSandboxURLs points a hosted sandbox's addresses at this lab: the tab
// with that machine and port, or else the player. A lab here has no such names.
func rewriteSandboxURLs(body string, url func(hostname, port string) string) string {
	return sandboxURL.ReplaceAllStringFunc(body, func(s string) string {
		m := sandboxURL.FindStringSubmatch(s)
		port, path := m[2], m[3]
		if port == "" {
			port = "443"
		}
		base := url(m[1], port)
		if base == "" {
			base = "/"
		}
		if path != "" {
			return strings.TrimRight(base, "/") + path
		}
		return base
	})
}

// fillVariables puts in the values, escaped: scripts wrote them. A variable
// that nobody set is shown as such; an empty one would end up in a login box.
func fillVariables(body string, valueOf func(hostname, key string) (string, bool)) string {
	var out strings.Builder
	pos := 0
	for _, m := range variable.FindAllStringSubmatchIndex(body, -1) {
		out.WriteString(body[pos:m[0]])
		key := body[m[2]:m[3]]
		hostname := ""
		if m[4] >= 0 {
			hostname = body[m[4]:m[5]]
		}
		value, set := valueOf(hostname, key)
		before := body[:m[0]]
		switch {
		case strings.LastIndexByte(before, '<') > strings.LastIndexByte(before, '>'):
			out.WriteString(escape.Replace(value)) // inside a tag, where an element would break it
		case set:
			out.WriteString(`<code class="rodeo-var" title="Click to copy">` + escape.Replace(value) + `</code>`)
		default:
			out.WriteString(`<span class="rodeo-var-missing">` + key + ` not set</span>`)
		}
		pos = m[1]
	}
	out.WriteString(body[pos:])
	return out.String()
}
