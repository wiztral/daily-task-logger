package tui

import (
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestEditorCommand(t *testing.T) {
	env := func(vals map[string]string) func(string) string {
		return func(k string) string { return vals[k] }
	}
	tests := []struct {
		name string
		goos string
		env  map[string]string
		want []string
	}{
		{"visual wins", "linux", map[string]string{"VISUAL": "nvim", "EDITOR": "nano"}, []string{"nvim"}},
		{"editor with args", "linux", map[string]string{"EDITOR": "code --wait"}, []string{"code", "--wait"}},
		{"quoted path", "windows", map[string]string{"EDITOR": `"C:\Program Files\Ed\ed.exe" -w`}, []string{`C:\Program Files\Ed\ed.exe`, "-w"}},
		{"blank visual skipped", "linux", map[string]string{"VISUAL": "  ", "EDITOR": "nano"}, []string{"nano"}},
		{"windows fallback", "windows", nil, []string{"notepad"}},
		{"unix fallback", "darwin", nil, []string{"vi"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := editorCommand(tt.goos, env(tt.env)); !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("editorCommand = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestEditLinksKeyCreatesFileAndSuspends(t *testing.T) {
	m, s := newTestModel(t)
	next, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("L")})
	m = next.(Model)
	if m.Err != nil || cmd == nil {
		t.Fatalf("L: err=%v cmd=%v; want an exec command", m.Err, cmd)
	}
	if _, err := os.Stat(s.LinksPath()); err != nil {
		t.Fatalf("links.md not created: %v", err)
	}
}

func TestEditorDoneShowsWarnings(t *testing.T) {
	m, s := newTestModel(t)
	if err := s.EnsureLinksFile(); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.LinksPath(), []byte("- [ok](https://x.y)\n- [bad\n- [bad2]\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	next, _ := m.Update(editorDoneMsg{})
	m = next.(Model)
	if m.Err == nil || !strings.Contains(m.Err.Error(), "links.md:2: not a link (and 1 more)") {
		t.Fatalf("Err = %v, want malformed-line warning", m.Err)
	}

	next, _ = m.Update(editorDoneMsg{err: errors.New("boom")})
	m = next.(Model)
	if m.Err == nil || !strings.Contains(m.Err.Error(), "editor: boom") {
		t.Fatalf("Err = %v, want editor failure", m.Err)
	}
}

func TestOpeningWorkspaceMigratesLinksJSON(t *testing.T) {
	m, s := newTestModel(t)
	if err := os.MkdirAll(s.BaseDir()+"/other", 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(s.BaseDir()+"/other/links.json", []byte(`[{"title":"A","url":"https://a.x"}]`), 0o644); err != nil {
		t.Fatal(err)
	}
	m.switchWorkspace("other")
	if m.Err != nil {
		t.Fatal(m.Err)
	}
	if data, err := os.ReadFile(s.LinksPath()); err != nil || string(data) != "- [A](https://a.x)\n" {
		t.Fatalf("links.md = %q, %v", data, err)
	}
}
