package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"daily-task-logger/internal/storage"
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
	if !sameDay(m.day.date, m0Date) {
		t.Skip("date changed during test")
	}
	if m.Err == nil || m.day.loadErr == nil {
		t.Fatalf("expected load error, got Err=%v LoadErr=%v", m.Err, m.day.loadErr)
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
	if m.Mode != ModeNav || m.Err == nil {
		t.Errorf("adding a task to an unreadable day was not refused (mode=%v, err=%v)", m.Mode, m.Err)
	}
	if !strings.Contains(strings.ToLower(m.View()), "read-only") {
		t.Errorf("View does not explain the day is read-only:\n%s", m.View())
	}

	// Even if an input mode is reached, submitting must not save.
	m.Mode = ModeAddTask
	m.TextInput.SetValue("new task")
	m = press(t, m, "enter")
	if m.Err == nil {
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

	if m.Err == nil {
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
	if m.Err != nil {
		t.Errorf("error not cleared on keypress: %v", m.Err)
	}
}

func TestWorkspaceSwitchDoesNotCreateEmptyLog(t *testing.T) {
	m, s := newTestModel(t)

	m = press(t, m, "w")
	m.TextInput.SetValue("other")
	m = press(t, m, "enter")
	if m.Err != nil {
		t.Fatalf("unexpected error: %v", m.Err)
	}
	if s.Workspace() != "other" {
		t.Fatalf("workspace = %q, want other", s.Workspace())
	}
	m = press(t, m, "]", "[", "h", "l", "l")
	if m.Err != nil {
		t.Fatalf("unexpected error: %v", m.Err)
	}

	logs, err := filepath.Glob(filepath.Join(s.BaseDir(), "*", "*.md"))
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
			day: day{tasks: []storage.Task{{TimeMinutes: tt.initial}}},
		}
		err := m.setOrAdjustTime(tt.input)
		if (err != nil) != tt.wantErr {
			t.Errorf("setOrAdjustTime(%d, %q) error = %v, wantErr %v", tt.initial, tt.input, err, tt.wantErr)
		}
		if m.day.tasks[0].TimeMinutes != tt.expected {
			t.Errorf("setOrAdjustTime(%d, %q) = %d, want %d", tt.initial, tt.input, m.day.tasks[0].TimeMinutes, tt.expected)
		}
	}
}

func TestInvalidTimeInputShowsError(t *testing.T) {
	m, _ := newTestModel(t)
	m = press(t, m, "o")
	m.TextInput.SetValue("task")
	m = press(t, m, "enter")
	if m.Err != nil || len(m.day.tasks) != 1 {
		t.Fatalf("setup failed: err=%v tasks=%v", m.Err, m.day.tasks)
	}

	m = press(t, m, "t")
	m.TextInput.SetValue("30m")
	m = press(t, m, "enter")
	if m.Err != nil || m.day.tasks[0].TimeMinutes != 30 {
		t.Fatalf("valid time not applied: err=%v time=%d", m.Err, m.day.tasks[0].TimeMinutes)
	}

	m = press(t, m, "t")
	m.TextInput.SetValue("+-5m")
	m = press(t, m, "enter")
	if m.Err == nil {
		t.Fatal("expected an error for invalid time input")
	}
	if m.day.tasks[0].TimeMinutes != 30 {
		t.Errorf("invalid input changed time to %d", m.day.tasks[0].TimeMinutes)
	}
	if !strings.Contains(m.View(), "invalid duration") {
		t.Errorf("View does not show the time error:\n%s", m.View())
	}
}

func addTask(t *testing.T, m Model, desc string) Model {
	t.Helper()
	m = press(t, m, "o")
	m.TextInput.SetValue(desc)
	m = press(t, m, "enter")
	if m.Err != nil {
		t.Fatalf("adding task %q: %v", desc, m.Err)
	}
	return m
}

func TestRolloverRefusesDoneTask(t *testing.T) {
	m, s := newTestModel(t)
	m = addTask(t, m, "finished")
	m = press(t, m, "enter") // mark done
	if !m.day.tasks[0].Done {
		t.Fatal("setup: task not done")
	}

	m = press(t, m, "y")
	if m.Err == nil || !strings.Contains(m.Err.Error(), "done") {
		t.Errorf("expected a refusal for a done task, got %v", m.Err)
	}
	tomorrow, err := s.LoadDay(m.day.date.AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	if len(tomorrow) != 0 {
		t.Errorf("done task was rolled over: %v", tomorrow)
	}
}

func TestRolloverTwiceDoesNotDuplicate(t *testing.T) {
	m, s := newTestModel(t)
	m = addTask(t, m, "carry me")
	m.day.tasks[0].TimeMinutes = 30

	m = press(t, m, "y")
	if m.Err != nil {
		t.Fatalf("first rollover failed: %v", m.Err)
	}
	m = press(t, m, "y")
	if m.Err == nil || !strings.Contains(m.Err.Error(), "already rolled over") {
		t.Errorf("second rollover not reported as already done: %v", m.Err)
	}

	tomorrow, err := s.LoadDay(m.day.date.AddDate(0, 0, 1))
	if err != nil {
		t.Fatal(err)
	}
	if len(tomorrow) != 1 {
		t.Fatalf("tomorrow has %d tasks, want 1: %v", len(tomorrow), tomorrow)
	}
	if got := tomorrow[0]; got.Description != "carry me" || got.Done || got.TimeMinutes != 0 {
		t.Errorf("rolled-over task = %+v", got)
	}
}

// update sends msg to m, then runs the returned command (briefly) and feeds
// back any list filter results, as the Bubbletea runtime would.
func update(t *testing.T, m Model, msg tea.Msg) (Model, tea.Cmd) {
	t.Helper()
	next, cmd := m.Update(msg)
	m = next.(Model)
	for _, fm := range filterResults(cmd) {
		next, _ = m.Update(fm)
		m = next.(Model)
	}
	return m, cmd
}

func filterResults(cmd tea.Cmd) []tea.Msg {
	if cmd == nil {
		return nil
	}
	ch := make(chan tea.Msg, 1)
	go func() { ch <- cmd() }()
	select {
	case msg := <-ch:
		switch msg := msg.(type) {
		case list.FilterMatchesMsg:
			return []tea.Msg{msg}
		case tea.BatchMsg:
			var out []tea.Msg
			for _, c := range msg {
				out = append(out, filterResults(c)...)
			}
			return out
		}
	case <-time.After(50 * time.Millisecond): // e.g. cursor blink ticks
	}
	return nil
}

func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	ch := make(chan tea.Msg, 1)
	go func() { ch <- cmd() }()
	select {
	case msg := <-ch:
		switch msg := msg.(type) {
		case tea.QuitMsg:
			return true
		case tea.BatchMsg:
			for _, c := range msg {
				if isQuit(c) {
					return true
				}
			}
		}
	case <-time.After(50 * time.Millisecond):
	}
	return false
}

func newLinkSearchModel(t *testing.T) Model {
	t.Helper()
	m, s := newTestModel(t)
	links := []storage.Link{
		{Title: "Go docs", URL: "https://go.dev/doc"},
		{Title: "Bubbletea", URL: "https://github.com/charmbracelet/bubbletea"},
		{Title: "Quarterly report", URL: "https://example.com/q"},
	}
	if err := s.SaveLinks(links); err != nil {
		t.Fatal(err)
	}
	m = press(t, m, "S")
	if m.Mode != ModeSearchLinks || m.Err != nil {
		t.Fatalf("link search not started: mode=%v err=%v", m.Mode, m.Err)
	}
	return m
}

func TestLinkSearchStartsFiltering(t *testing.T) {
	m := newLinkSearchModel(t)
	if m.LinkList.FilterState() != list.Filtering {
		t.Fatalf("filter state = %v, want Filtering", m.LinkList.FilterState())
	}
	if n := len(m.LinkList.VisibleItems()); n != 3 {
		t.Fatalf("before typing, %d links visible, want 3", n)
	}

	for _, r := range "bubble" {
		m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
	}
	visible := m.LinkList.VisibleItems()
	if len(visible) != 1 || visible[0].(linkItem).link.Title != "Bubbletea" {
		t.Fatalf("typing did not narrow the list: %v", visible)
	}

	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyEnter})
	if m.Mode != ModeNav || len(m.day.tasks) != 1 || m.day.tasks[0].Description != "Bubbletea" {
		t.Errorf("enter did not create the task: mode=%v tasks=%v", m.Mode, m.day.tasks)
	}
}

func TestLinkSearchQDoesNotQuit(t *testing.T) {
	m := newLinkSearchModel(t)

	// While typing a filter, q is text.
	m, cmd := update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if isQuit(cmd) {
		t.Fatal("q while filtering quit the app")
	}
	if m.Mode != ModeSearchLinks || m.LinkList.FilterValue() != "q" {
		t.Fatalf("q not typed into filter: mode=%v filter=%q", m.Mode, m.LinkList.FilterValue())
	}

	// Tab does not leave the filter input, so q after it is still text.
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyTab})
	m, cmd = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if isQuit(cmd) {
		t.Fatal("q in link search quit the app")
	}
	if m.Mode != ModeSearchLinks || m.LinkList.FilterState() != list.Filtering || m.LinkList.FilterValue() != "qq" {
		t.Errorf("tab left the filter input: mode=%v state=%v filter=%q", m.Mode, m.LinkList.FilterState(), m.LinkList.FilterValue())
	}

	// Esc returns to navigation.
	m = press(t, m, "esc")
	if m.Mode != ModeNav {
		t.Errorf("esc did not leave link search: mode=%v", m.Mode)
	}
}

func TestLinkSearchArrowsStayInFilter(t *testing.T) {
	m := newLinkSearchModel(t)
	m.LinkList.SetSize(80, 20)
	moves := []struct {
		msg  tea.KeyMsg
		want int
	}{
		{tea.KeyMsg{Type: tea.KeyDown}, 1},
		{tea.KeyMsg{Type: tea.KeyCtrlN}, 2},
		{tea.KeyMsg{Type: tea.KeyUp}, 1},
		{tea.KeyMsg{Type: tea.KeyCtrlK}, 0},
		{tea.KeyMsg{Type: tea.KeyCtrlJ}, 1},
		{tea.KeyMsg{Type: tea.KeyCtrlP}, 0},
		{tea.KeyMsg{Type: tea.KeyTab}, 0},
		{tea.KeyMsg{Type: tea.KeyShiftTab}, 0},
	}
	for _, mv := range moves {
		m, _ = update(t, m, mv.msg)
		if m.Mode != ModeSearchLinks || m.LinkList.FilterState() != list.Filtering {
			t.Fatalf("%s left the filter input: mode=%v state=%v", mv.msg, m.Mode, m.LinkList.FilterState())
		}
		if got := m.LinkList.Index(); got != mv.want {
			t.Fatalf("after %s: index = %d, want %d", mv.msg, got, mv.want)
		}
	}

	// Typing still edits the filter after navigating.
	m, _ = update(t, m, tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("go")})
	if m.LinkList.FilterValue() != "go" {
		t.Errorf("filter = %q, want %q", m.LinkList.FilterValue(), "go")
	}
}

func TestLinkSearchHidesListHelp(t *testing.T) {
	m := newLinkSearchModel(t)
	m.LinkList.SetSize(80, 20)
	v := m.View()
	if strings.Contains(v, "apply filter") {
		t.Errorf("list's built-in help rendered:\n%s", v)
	}
	if !strings.Contains(v, "enter: select") {
		t.Errorf("our help line missing:\n%s", v)
	}
}

func addLink(t *testing.T, m Model, title, url string) Model {
	t.Helper()
	m = press(t, m, "a", title, "enter", url, "enter")
	return m
}

func TestAddLinkPrependsHTTPS(t *testing.T) {
	m, s := newTestModel(t)
	m = addLink(t, m, "Example", "example.com")
	if m.Err != nil || m.Mode != ModeNav {
		t.Fatalf("add failed: mode=%v err=%v", m.Mode, m.Err)
	}
	links, err := s.LoadLinks()
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 1 || links[0].URL != "https://example.com" {
		t.Fatalf("links = %v, want one with URL https://example.com", links)
	}
}

func TestAddLinkRejectsUnsupportedScheme(t *testing.T) {
	m, s := newTestModel(t)
	m = addLink(t, m, "FTP", "ftp://x")
	if m.Err == nil {
		t.Fatal("expected an error for ftp://x")
	}
	if m.Mode != ModeAddLinkURL || m.LinkInput.Value() != "ftp://x" {
		t.Errorf("URL input not kept open: mode=%v value=%q", m.Mode, m.LinkInput.Value())
	}
	links, err := s.LoadLinks()
	if err != nil {
		t.Fatal(err)
	}
	if len(links) != 0 {
		t.Errorf("invalid link saved: %v", links)
	}
}

func sameDay(a, b time.Time) bool { return a.Format("2006-01-02") == b.Format("2006-01-02") }

func TestEveryModeHasSpec(t *testing.T) {
	for mode := ModeNav; mode <= ModeAddLinkURL; mode++ {
		spec, ok := modes[mode]
		if !ok {
			t.Fatalf("mode %d has no entry in modes", mode)
		}
		if spec.help == "" {
			t.Errorf("mode %d has no help text", mode)
		}
		if (spec.input == nil) != (spec.submit == nil) || (spec.input == nil) != (spec.prompt == "") {
			t.Errorf("mode %d: input, submit and prompt must be set together", mode)
		}
	}
}
