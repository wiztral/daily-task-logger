package storage

import (
	"fmt"
	"regexp"
	"strings"
)

// Task is one entry of a daily log: a markdown checkbox line with an optional
// link URL and the time spent on it.
type Task struct {
	Done        bool
	Description string
	URL         string
	TimeMinutes int
}

// taskRegex matches a full task line. The description is greedy and the
// time suffix is anchored to the end of the line, so a description that
// itself contains " (Time: ...)" round-trips intact.
var taskRegex = regexp.MustCompile(`^- \[([ xX])\] (.*) \(Time: ([^()]*)\)\s*$`)
var simpleRegex = regexp.MustCompile(`^- \[([ xX])\] (.*)$`)

// ParseLine parses a markdown task line ("- [ ] ..." or "- [x]/[X] ...").
// It returns nil for any other line. A "(Time: ...)" suffix that is not a
// valid duration is kept as part of the description rather than dropped.
func ParseLine(line string) *Task {
	done, rawDesc, minutes, ok := matchLine(line)
	if !ok {
		return nil
	}
	desc, url := parseDescription(rawDesc)
	return &Task{
		Done:        done != " ",
		Description: desc,
		URL:         url,
		TimeMinutes: minutes,
	}
}

// matchLine splits a task line into its checkbox mark, raw description and
// logged minutes. A line with a valid "(Time: ...)" suffix yields its
// duration; any other task line yields the whole rest as the description.
func matchLine(line string) (done, rawDesc string, minutes int, ok bool) {
	if matches := taskRegex.FindStringSubmatch(line); matches != nil {
		if d, err := ParseDuration(matches[3]); err == nil {
			return matches[1], matches[2], d, true
		}
	}
	if matches := simpleRegex.FindStringSubmatch(line); matches != nil {
		return matches[1], matches[2], 0, true
	}
	return "", "", 0, false
}

// parseDescription splits a raw description into text and URL. A raw value
// of the form "[title](url)" is a link; brackets in plain text are escaped
// on write (see escapeText) so they are not mistaken for one.
func parseDescription(raw string) (desc, url string) {
	if strings.HasPrefix(raw, "[") && strings.HasSuffix(raw, ")") {
		for i := 1; i < len(raw)-1; i++ {
			switch raw[i] {
			case '\\':
				i++
			case ']':
				if raw[i+1] == '(' {
					return unescapeText(raw[1:i]), raw[i+2 : len(raw)-1]
				}
			}
		}
	}
	return unescapeText(raw), ""
}

var textEscaper = strings.NewReplacer(`\`, `\\`, `[`, `\[`, `]`, `\]`)

// escapeText escapes every backslash and bracket in s.
func escapeText(s string) string { return textEscaper.Replace(s) }

// escapeDescription escapes s like escapeText, except that well-formed
// inline markdown links ("see [docs](https://x.y)") not at the very start are
// left as written so they stay clickable in other markdown viewers. A link at
// the start is escaped so it is not read back as the task's own link. The
// result unescapes back to s exactly (see inlineLinkLen).
func escapeDescription(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); {
		if i > 0 && s[i] == '[' {
			if n := inlineLinkLen(s[i:]); n > 0 {
				b.WriteString(s[i : i+n])
				i += n
				continue
			}
		}
		if strings.IndexByte(`\[]`, s[i]) >= 0 {
			b.WriteByte('\\')
		}
		b.WriteByte(s[i])
		i++
	}
	return b.String()
}

// inlineLinkLen returns the length of the well-formed inline link
// "[text](url)" at the start of s, or 0 if there is none. To keep escaping
// lossless, text must not contain brackets or backslashes, and url must not
// contain whitespace, brackets or backslashes and must have balanced
// parentheses.
func inlineLinkLen(s string) int {
	if !strings.HasPrefix(s, "[") {
		return 0
	}
	end := strings.IndexAny(s[1:], `[]\`)
	if end < 0 || s[1+end] != ']' {
		return 0
	}
	open := 1 + end + 1
	if open >= len(s) || s[open] != '(' {
		return 0
	}
	depth := 0
	for j := open + 1; j < len(s); j++ {
		switch s[j] {
		case '(':
			depth++
		case ')':
			if depth == 0 {
				if j == open+1 {
					return 0 // empty url
				}
				return j + 1
			}
			depth--
		case '[', ']', '\\', ' ', '\t':
			return 0
		}
	}
	return 0
}

func unescapeText(s string) string {
	if !strings.Contains(s, `\`) {
		return s
	}
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) && strings.IndexByte(`\[]`, s[i+1]) >= 0 {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}

// String renders t as a markdown task line that ParseLine reads back losslessly.
func (t Task) String() string {
	doneStr := " "
	if t.Done {
		doneStr = "x"
	}
	desc := escapeDescription(t.Description)
	if t.URL != "" {
		// The title is fully escaped so its first unescaped "](" is the link's.
		desc = fmt.Sprintf("[%s](%s)", escapeText(t.Description), t.URL)
	}
	return fmt.Sprintf("- [%s] %s (Time: %s)", doneStr, desc, FormatMinutes(t.TimeMinutes))
}

// FormatMinutes renders a duration in minutes as "0m", "45m", "1h" or "1h 20m".
func FormatMinutes(m int) string {
	if m == 0 {
		return "0m"
	}
	h := m / 60
	remM := m % 60
	if h > 0 && remM > 0 {
		return fmt.Sprintf("%dh %dm", h, remM)
	} else if h > 0 {
		return fmt.Sprintf("%dh", h)
	}
	return fmt.Sprintf("%dm", remM)
}
