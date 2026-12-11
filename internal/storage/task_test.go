package storage

import (
	"testing"
)

func TestParseLine(t *testing.T) {
	tests := []struct {
		line string
		desc string
		done bool
		time int
	}{
		{"- [ ] Simple task", "Simple task", false, 0},
		{"- [x] Done task", "Done task", true, 0},
		{"- [ ] Task with time (Time: 45m)", "Task with time", false, 45},
		{"- [x] Complex time (Time: 1h 20m)", "Complex time", true, 80},
		{"- [ ] Min suffix (Time: 10min)", "Min suffix", false, 10},
		{"- [ ] Compact (Time: 1h20m)", "Compact", false, 80},
		{"- [ ] Mins suffix (Time: 10mins)", "Mins suffix", false, 10},
		// An unparseable time is kept in the description, not dropped.
		{"- [ ] Bad time (Time: soon)", "Bad time (Time: soon)", false, 0},
	}

	for _, tt := range tests {
		got := ParseLine(tt.line)
		if got == nil {
			t.Errorf("ParseLine(%q) = nil, want task", tt.line)
			continue
		}
		if got.Description != tt.desc || got.Done != tt.done || got.TimeMinutes != tt.time {
			t.Errorf("ParseLine(%q) = %+v, want %+v", tt.line, got, tt)
		}
	}
}

func TestFormatMinutes(t *testing.T) {
	tests := []struct {
		m    int
		want string
	}{
		{0, "0m"},
		{45, "45m"},
		{60, "1h"},
		{80, "1h 20m"},
	}

	for _, tt := range tests {
		if got := FormatMinutes(tt.m); got != tt.want {
			t.Errorf("FormatMinutes(%d) = %q, want %q", tt.m, got, tt.want)
		}
	}
}

func TestParseLineUppercaseX(t *testing.T) {
	got := ParseLine("- [X] Shouty (Time: 5m)")
	if got == nil || !got.Done || got.Description != "Shouty" || got.TimeMinutes != 5 {
		t.Fatalf("ParseLine([X]) = %+v", got)
	}
}

func TestParseLineNonTask(t *testing.T) {
	for _, line := range []string{"", "# Heading", "some note", "  - [ ] indented", "- [y] nope", "- [ ]"} {
		if got := ParseLine(line); got != nil {
			t.Errorf("ParseLine(%q) = %+v, want nil", line, got)
		}
	}
}

func TestTaskStringRoundTrip(t *testing.T) {
	tasks := []Task{
		{Description: "plain", TimeMinutes: 30},
		{Done: true, Description: "has (Time: 5m) inside", TimeMinutes: 90},
		{Description: "[a](b)"},
		{Description: `back\slash [x] and \[`},
		{Description: "title]with(bracket", URL: "https://e.x/wiki/Foo_(bar)"},
		{Description: "", URL: "u"},
		{Description: "trailing paren (Time: 1h)"},
		{Description: "  spaced  "},
		{Description: "bad suffix (Time: soon)", TimeMinutes: 15},
		{Description: "see [x](y) and [z](https://e.x/a_(b))"},
		{Description: "[lead](link) then [mid](m)"},
		{Description: "stray [ and ] with [a](b c) and [a\\b](c)"},
		{Description: `x\[a](b)`},
		{Description: "see [x](y)", URL: "https://u"},
		{Description: "[](u) and [e]()"},
	}
	for _, want := range tasks {
		line := want.String()
		got := ParseLine(line)
		if got == nil || *got != want {
			t.Errorf("round trip via %q: got %+v, want %+v", line, got, want)
		}
	}
}

func TestInlineLinksNotEscaped(t *testing.T) {
	// Older files may contain inline links mid-description; they must be read
	// and written back unchanged, not escaped.
	line := "- [ ] see [x](https://y.z/(1)) and [a] (Time: 5m)"
	got := ParseLine(line)
	if got == nil || got.Description != "see [x](https://y.z/(1)) and [a]" || got.URL != "" {
		t.Fatalf("ParseLine = %+v", got)
	}
	want := `- [ ] see [x](https://y.z/(1)) and \[a\] (Time: 5m)`
	if s := got.String(); s != want {
		t.Fatalf("String() = %q, want %q", s, want)
	}
}
