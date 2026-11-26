package docs

import (
	"html"
	"regexp"
	"strings"
)

// Inline components sit inside a line of text, a list item or a table cell,
// so they cannot use the own-line rule of components.go:
//
//	| Editor | <Badge type="success">Done</Badge> |
//	We go live in <Countdown to="2027-01-01" />.
//	Price: <Placeholder>to be decided</Placeholder>
//
// expandInline rewrites them to <span> before Markdown parsing. CommonMark
// passes inline raw HTML through and still parses the Markdown between the
// tags. Fenced code and `code spans` are left alone, so a page can show the
// syntax.

var (
	badgeRe       = regexp.MustCompile(`<Badge\b((?:[^>"']|"[^"]*"|'[^']*')*?)>(.*?)</Badge>`)
	placeholderRe = regexp.MustCompile(`<Placeholder\s*>(.*?)</Placeholder>`)
	countdownRe   = regexp.MustCompile(`<Countdown\b((?:[^>"']|"[^"]*"|'[^']*')*?)\s*/>`)
	isoDateRe     = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`)
)

// badgeTypes maps what authors write to the five colours a badge has. The
// status words a project tracks work with (done, built, in progress, next)
// are aliases, so a status table reads naturally.
var badgeTypes = map[string]string{
	"success": "success", "done": "success", "live": "success", "ok": "success",
	"info": "info", "built": "info",
	"warn": "warn", "warning": "warn", "progress": "warn", "busy": "warn", "proposal": "warn",
	"error": "error", "danger": "error", "blocked": "error",
	"idea": "idea", "tip": "idea",
	"neutral": "neutral", "todo": "neutral", "next": "neutral", "open": "neutral",
}

func badgeType(t string) string {
	if v := badgeTypes[strings.ToLower(strings.TrimSpace(t))]; v != "" {
		return v
	}
	return "neutral"
}

func expandInline(src string) string {
	lines := strings.Split(src, "\n")
	fence := ""
	for i, line := range lines {
		if m := fenceRe.FindStringSubmatch(line); m != nil {
			marker := m[1]
			if fence == "" {
				fence = marker
			} else if marker[0] == fence[0] && len(marker) >= len(fence) {
				fence = ""
			}
			continue
		}
		if fence != "" || !strings.Contains(line, "<") {
			continue
		}
		lines[i] = outsideCodeSpans(line, inlineHTML)
	}
	return strings.Join(lines, "\n")
}

// outsideCodeSpans applies f to the parts of a line that are not inside
// backtick code spans.
func outsideCodeSpans(line string, f func(string) string) string {
	var b strings.Builder
	for line != "" {
		start := strings.IndexByte(line, '`')
		if start < 0 {
			b.WriteString(f(line))
			break
		}
		b.WriteString(f(line[:start]))
		ticks := len(line[start:]) - len(strings.TrimLeft(line[start:], "`"))
		marker := line[start : start+ticks]
		end := strings.Index(line[start+ticks:], marker)
		if end < 0 {
			b.WriteString(line[start:])
			break
		}
		stop := start + ticks + end + ticks
		b.WriteString(line[start:stop])
		line = line[stop:]
	}
	return b.String()
}

func inlineHTML(s string) string {
	s = badgeRe.ReplaceAllStringFunc(s, func(m string) string {
		sub := badgeRe.FindStringSubmatch(m)
		return `<span class="fd-badge" data-type="` + badgeType(parseAttrs(sub[1])["type"]) + `">` + sub[2] + `</span>`
	})
	s = placeholderRe.ReplaceAllString(s, `<span class="fd-placeholder">$1</span>`)
	s = countdownRe.ReplaceAllStringFunc(s, func(m string) string {
		return countdownHTML(parseAttrs(countdownRe.FindStringSubmatch(m)[1]))
	})
	return s
}

// countdownHTML is the server's half of a countdown: the date itself, which
// is what a reader without JavaScript (or a search index) sees. The site
// replaces the text with the time left, in the page's language, on load.
func countdownHTML(a attrs) string {
	to := strings.TrimSpace(a["to"])
	if !isoDateRe.MatchString(to) {
		return `<span class="fd-countdown" data-invalid>` + html.EscapeString(to) + `</span>`
	}
	unit := a["unit"]
	if unit != "weeks" && unit != "both" {
		unit = "days"
	}
	return `<span class="fd-countdown" data-to="` + to + `" data-unit="` + unit + `"><time datetime="` + to + `">` + to + `</time></span>`
}
