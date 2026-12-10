package tui

import (
	"daily-task-logger/internal/storage"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func newTestModel(t *testing.T) (Model, *storage.Store) {
	t.Helper()
	s, err := storage.NewStoreAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return NewModel(s), s
}

func press(t *testing.T, m Model, keys ...string) Model {
	t.Helper()
	for _, k := range keys {
		var msg tea.KeyMsg
		switch k {
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(k)}
		}
		next, _ := m.Update(msg)
		m = next.(Model)
	}
	return m
}

func TestLoadErrorShownAndDayNotOverwritten(t *testing.T) {
	s, err := storage.NewStoreAt(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(s.WorkspaceDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	// A line longer than the scanner limit makes the log unreadable.
	m0Date := time.Now()
	path := s.FilePath(m0Date)
	unreadable := "- [ ] " + strings.Repeat("x", 2*1024*1024) + "\n"
	if err := os.WriteFile(path, []byte(unreadable), 0o644); err != nil {
		t.Fatal(err)
	}

	m := NewModel(s)
	if !sameDay(m.CurrentDate, m0Date) {
		t.Skip("date changed during test")
	}
	if m.Error == nil || m.LoadErr == nil {
		t.Fatalf("expected load error, got Error=%v LoadErr=%v", m.Error, m.LoadErr)
	}
	if !strings.Contains(m.View(), "Error:") {
		t.Errorf("View does not show the load error:\n%s", m.View())
	}

	// Make the file readable again so only the TUI guard can prevent the
	// overwrite, then try to add a task.
	const original = "- [ ] keep me (Time: 5m)\n"
	if err := os.WriteFile(path, []byte(original), 0o644); err != nil {
		t.Fatal(err)
	}
	m = press(t, m, "o")
	if m.Mode != ModeNav || m.Error == nil {
		t.Errorf("adding a task to an unreadable day was not refused (mode=%v, err=%v)", m.Mode, m.Error)
	}
	if !strings.Contains(strings.ToLower(m.View()), "read-only") {
		t.Errorf("View does not explain the day is read-only:\n%s", m.View())
	}

	// Even if an input mode is reached, submitting must not save.
	m.Mode = ModeAddTask
	m.TextInput.SetValue("new task")
	m = press(t, m, "enter")
	if m.Error == nil {
		t.Error("expected an error refusing to save an unreadable day")
	}

	got, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != original {
		t.Errorf("unreadable day was overwritten: %q", got)
	}
}

func TestInvalidWorkspaceNameShowsError(t *testing.T) {
	m, s := newTestModel(t)
	before := s.Workspace()

	m = press(t, m, "w")
	m.TextInput.SetValue("../evil")
	m = press(t, m, "enter")

	if m.Error == nil {
		t.Fatal("expected a validation error for an invalid workspace name")
	}
	if s.Workspace() != before {
		t.Errorf("workspace changed to %q", s.Workspace())
	}
	if !strings.Contains(m.View(), "invalid workspace name") {
		t.Errorf("View does not show the validation error:\n%s", m.View())
	}

	// The error clears on the next keypress.
	m = press(t, m, "j")
	if m.Error != nil {
		t.Errorf("error not cleared on keypress: %v", m.Error)
	}
}

func TestWorkspaceSwitchDoesNotCreateEmptyLog(t *testing.T) {
	m, s := newTestModel(t)

	m = press(t, m, "w")
	m.TextInput.SetValue("other")
	m = press(t, m, "enter")
	if m.Error != nil {
		t.Fatalf("unexpected error: %v", m.Error)
	}
	if s.Workspace() != "other" {
		t.Fatalf("workspace = %q, want other", s.Workspace())
	}
	m = press(t, m, "]", "[", "h", "l", "l")
	if m.Error != nil {
		t.Fatalf("unexpected error: %v", m.Error)
	}

	logs, err := filepath.Glob(filepath.Join(s.BaseDir, "*", "*.md"))
	if err != nil {
		t.Fatal(err)
	}
	if len(logs) != 0 {
		t.Errorf("switching workspace or day created logs: %v", logs)
	}
}

func TestSetOrAdjustTime(t *testing.T) {
	tests := []struct {
		initial  int
		input    string
		expected int
		wantErr  bool
	}{
		{0, "30m", 30, false},
		{30, "+15m", 45, false},
		{45, "-10m", 35, false},
		{60, "1h 20m", 80, false},
		{60, "1h20m", 80, false},
		{0, "+1h", 60, false},
		{10, "+1min", 11, false},
		{10, "+10mins", 20, false},
		{20, "-10min", 10, false},
		{5, "-10m", 0, false}, // No negative time
		{0, "1h 3min", 63, false},
		{0, "  2H  ", 120, false},
		{0, "45", 45, false},
		{45, "invalid", 45, true}, // Should not reset to 0
		{45, "+abc", 45, true},
		{45, "1h xyz", 45, true},
		{45, "+-5m", 45, true},
		{45, "--5m", 45, true},
		{45, "+", 45, true},
	}

	for _, tt := range tests {
		m := Model{
			Tasks:  []storage.Task{{TimeMinutes: tt.initial}},
			Cursor: 0,
		}
		err := m.setOrAdjustTime(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("setOrAdjustTime(%d, %q) error = %v, wantErr %v", tt.initial, tt.input, err, tt.wantErr)
		}
		if m.Tasks[0].TimeMinutes != tt.expected {
			t.Errorf("setOrAdjustTime(%d, %q) = %d, want %d", tt.initial, tt.input, m.Tasks[0].TimeMinutes, tt.expected)
		}
	}
}

func TestInvalidTimeInputShowsError(t *testing.T) {
	m, _ := newTestModel(t)
	m = press(t, m, "o")
	m.TextInput.SetValue("task")
	m = press(t, m, "enter")
	if m.Error != nil || len(m.Tasks) != 1 {
		t.Fatalf("setup failed: err=%v tasks=%v", m.Error, m.Tasks)
	}

	m = press(t, m, "t")
	m.TextInput.SetValue("30m")
	m = press(t, m, "enter")
	if m.Error != nil || m.Tasks[0].TimeMinutes != 30 {
		t.Fatalf("valid time not applied: err=%v time=%d", m.Error, m.Tasks[0].TimeMinutes)
	}

	m = press(t, m, "t")
	m.TextInput.SetValue("+-5m")
	m = press(t, m, "enter")
	if m.Error == nil {
		t.Fatal("expected an error for invalid time input")
	}
	if m.Tasks[0].TimeMinutes != 30 {
		t.Errorf("invalid input changed time to %d", m.Tasks[0].TimeMinutes)
	}
	if !strings.Contains(m.View(), "invalid duration") {
		t.Errorf("View does not show the time error:\n%s", m.View())
	}
}

func sameDay(a, b time.Time) bool { return a.Format("2006-01-02") == b.Format("2006-01-02") }
