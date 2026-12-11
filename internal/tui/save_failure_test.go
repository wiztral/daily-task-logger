package tui

import (
	"os"
	"path/filepath"
	"slices"
	"testing"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wiztral/daily-task-logger/internal/storage"
)

// breakSave makes every save of m's day fail by putting a non-empty
// directory where its log file goes. Loading has already happened.
func breakSave(t *testing.T, m Model) {
	t.Helper()
	path := m.Store.FilePath(m.day.date)
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(path, "blocker"), 0o755); err != nil {
		t.Fatal(err)
	}
}

func TestFailedSaveRollsBackDay(t *testing.T) {
	seed := []storage.Task{
		{Description: "first", URL: "https://a.example", TimeMinutes: 10},
		{Description: "second", TimeMinutes: 20},
		{Description: "third", Done: true},
	}
	tests := []struct {
		name  string
		setup func(t *testing.T, m Model) Model // runs before the save breaks
		keys  []tea.KeyMsg
	}{
		{name: "add", keys: append([]tea.KeyMsg{runes("o")}, append(typeText("new"), enterKey())...)},
		{name: "edit", keys: append([]tea.KeyMsg{runes("i")}, append(typeText("x"), enterKey())...)},
		{name: "time", keys: append([]tea.KeyMsg{runes("t")}, append(typeText("+15m"), enterKey())...)},
		{name: "toggle", keys: []tea.KeyMsg{enterKey()}},
		{name: "delete", keys: []tea.KeyMsg{runes("d")}},
		{name: "move down", keys: []tea.KeyMsg{runes("J")}},
		{name: "move up", keys: []tea.KeyMsg{runes("j"), runes("K")}},
		{name: "attach link", setup: startSearch(IntentAttach), keys: []tea.KeyMsg{enterKey()}},
		{name: "task from link", setup: startSearch(IntentCreate), keys: []tea.KeyMsg{enterKey()}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			m, s := newTestModel(t)
			if err := s.SaveDay(m.day.date, seed); err != nil {
				t.Fatal(err)
			}
			if err := s.SaveLinks([]storage.Link{{Title: "Go", URL: "https://go.dev"}}); err != nil {
				t.Fatal(err)
			}
			m.loadDay()
			if tt.setup != nil {
				m = tt.setup(t, m)
			}
			breakSave(t, m)

			var lastErr error
			for _, k := range tt.keys {
				before := slices.Clone(m.day.tasks)
				cursor := m.day.cursor
				m, _ = update(t, m, k)
				lastErr = m.Err
				// Only cursor moves may change state while saves fail.
				if k.String() != "j" {
					if !slices.Equal(m.day.tasks, before) || m.day.cursor != cursor {
						t.Fatalf("after %q: tasks=%v cursor=%d, want unchanged %v cursor=%d",
							k.String(), m.day.tasks, m.day.cursor, before, cursor)
					}
				}
			}
			if lastErr == nil {
				t.Error("failed save did not set Err")
			}
			if !slices.Equal(m.day.tasks, seed) {
				t.Errorf("tasks = %v, want %v", m.day.tasks, seed)
			}
		})
	}
}

func startSearch(intent LinkIntent) func(t *testing.T, m Model) Model {
	return func(t *testing.T, m Model) Model {
		t.Helper()
		m.startLinkSearch(intent)
		if m.Mode != ModeSearchLinks {
			t.Fatalf("link search not started: %v", m.Err)
		}
		return m
	}
}

func runes(s string) tea.KeyMsg { return tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(s)} }
func enterKey() tea.KeyMsg      { return tea.KeyMsg{Type: tea.KeyEnter} }

func typeText(s string) []tea.KeyMsg {
	var out []tea.KeyMsg
	for _, r := range s {
		out = append(out, runes(string(r)))
	}
	return out
}

func TestCtrlCQuitsFromEveryMode(t *testing.T) {
	ctrlC := tea.KeyMsg{Type: tea.KeyCtrlC}
	for mode := range modes {
		m, s := newTestModel(t)
		if err := s.SaveDay(m.day.date, []storage.Task{{Description: "a"}}); err != nil {
			t.Fatal(err)
		}
		if err := s.SaveLinks([]storage.Link{{Title: "Go", URL: "https://go.dev"}}); err != nil {
			t.Fatal(err)
		}
		m.loadDay()
		switch {
		case mode == ModeSearchLinks:
			m.startLinkSearch(IntentAttach)
		case modes[mode].input != nil:
			m.beginInput(mode, "text")
		}
		if m.Mode != mode {
			t.Fatalf("could not enter mode %v", mode)
		}
		_, cmd := m.Update(ctrlC)
		if !isQuit(cmd) {
			t.Errorf("ctrl+c in mode %v did not quit", mode)
		}
	}
}
