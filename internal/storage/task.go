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
// It returns nil for any other line.
func ParseLine(line string) *Task {
	if matches := taskRegex.FindStringSubmatch(line); matches != nil {
		desc, url := parseDescription(matches[2])
		return &Task{
			Done:        matches[1] != " ",
			Description: desc,
			URL:         url,
			TimeMinutes: parseTime(matches[3]),
		}
	}

	if matches := simpleRegex.FindStringSubmatch(line); matches != nil {
		desc, url := parseDescription(matches[2])
		return &Task{
			Done:        matches[1] != " ",
			Description: desc,
			URL:         url,
		}
	}

	return nil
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

func escapeText(s string) string { return textEscaper.Replace(s) }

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

func parseTime(s string) int {
	total := 0
	// Normalize "min" to "m"
	s = strings.ReplaceAll(s, "min", "m")

	parts := strings.Fields(s)
	for _, p := range parts {
		if strings.HasSuffix(p, "h") {
			var h int
			fmt.Sscanf(p, "%dh", &h)
			total += h * 60
		} else if strings.HasSuffix(p, "m") {
			var m int
			fmt.Sscanf(p, "%dm", &m)
			total += m
		}
	}
	return total
}

// String renders t as a markdown task line that ParseLine reads back losslessly.
func (t Task) String() string {
	doneStr := " "
	if t.Done {
		doneStr = "x"
	}
	desc := escapeText(t.Description)
	if t.URL != "" {
		desc = fmt.Sprintf("[%s](%s)", desc, t.URL)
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
