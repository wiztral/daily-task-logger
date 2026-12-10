package tui

import (
	"daily-task-logger/internal/storage"
	"fmt"
	"io"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

type Mode int

const (
	ModeNav Mode = iota
	ModeAddTask
	ModeEditTask
	ModeEditTime
	ModeWorkspace
	ModeSearchLinks
	ModeAddLinkTitle
	ModeAddLinkURL
)

// LinkIntent says what choosing a link in link search does.
type LinkIntent int

const (
	// IntentAttach attaches the chosen link to the selected task.
	IntentAttach LinkIntent = iota
	// IntentCreate creates a new task from the chosen link.
	IntentCreate
)

type linkItem struct {
	link storage.Link
}

func (i linkItem) Title() string       { return i.link.Title }
func (i linkItem) Description() string { return i.link.URL }
func (i linkItem) FilterValue() string { return i.link.Title + " " + i.link.URL }

type linkDelegate struct{}

func (d linkDelegate) Height() int                               { return 1 }
func (d linkDelegate) Spacing() int                              { return 0 }
func (d linkDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd { return nil }
func (d linkDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	i, ok := listItem.(linkItem)
	if !ok {
		return
	}

	str := fmt.Sprintf("%s (%s)", i.link.Title, i.link.URL)
	fn := NormalStyle.Render
	cursor := " "

	if index == m.Index() {
		fn = SelectedStyle.Render
		cursor = ">"
	}

	fmt.Fprintf(w, "%s %s", cursor, fn(str))
}

type Model struct {
	Store        *storage.Store
	CurrentDate  time.Time
	Tasks        []storage.Task
	Cursor       int
	Mode         Mode
	TextInput    textinput.Model
	LinkList     list.Model
	LinkInput    textinput.Model
	LinkIntent   LinkIntent
	NewLinkTitle string
	// Error is the last storage or input error, shown in the View. It is
	// cleared on the next keypress.
	Error error
	// LoadErr is set when the log for CurrentDate could not be read. While
	// set, the day is read-only so a save cannot overwrite the unreadable file.
	LoadErr error
	Width   int
	Height  int
}

func NewModel(s *storage.Store) Model {
	ti := textinput.New()
	ti.Focus()
	ti.PlaceholderStyle = PlaceholderStyle

	li := textinput.New()
	li.Focus()
	li.PlaceholderStyle = PlaceholderStyle

	ll := list.New([]list.Item{}, linkDelegate{}, 0, 0)
	ll.Title = "Search Links"
	ll.SetShowStatusBar(false)
	// q must type into the filter, never quit; ctrl+c is handled in Update.
	ll.DisableQuitKeybindings()

	ll.KeyMap.CursorUp = key.NewBinding(
		key.WithKeys("up", "k", "ctrl+p"),
		key.WithHelp("↑/k/ctrl+p", "up"),
	)
	ll.KeyMap.CursorDown = key.NewBinding(
		key.WithKeys("down", "j", "ctrl+n"),
		key.WithHelp("↓/j/ctrl+n", "down"),
	)

	m := Model{
		Store:       s,
		CurrentDate: time.Now(),
		Mode:        ModeNav,
		TextInput:   ti,
		LinkInput:   li,
		LinkList:    ll,
	}
	m.loadDay()
	return m
}

func (m Model) GetTotalTime() int {
	total := 0
	for _, t := range m.Tasks {
		total += t.TimeMinutes
	}
	return total
}

// loadDay replaces Tasks with the log for CurrentDate in the current
// workspace. If the log cannot be read, Tasks is emptied, the day is marked
// read-only (LoadErr) and the error is shown.
func (m *Model) loadDay() {
	tasks, err := m.Store.LoadDay(m.CurrentDate)
	if err != nil {
		m.Tasks = []storage.Task{}
		m.LoadErr = err
		m.Error = err
		return
	}
	m.Tasks = tasks
	m.LoadErr = nil
}

// canEdit reports whether the current day may be modified. It sets Error
// when the day is read-only because its log could not be read.
func (m *Model) canEdit() bool {
	if m.LoadErr != nil {
		m.Error = fmt.Errorf("day is read-only because its log could not be read: %w", m.LoadErr)
		return false
	}
	return true
}

// saveDay writes Tasks to the log for CurrentDate in the current workspace.
// It refuses to write when the day failed to load, so an unreadable log is
// never overwritten with an empty or partial task list.
func (m *Model) saveDay() {
	if !m.canEdit() {
		return
	}
	if err := m.Store.SaveDay(m.CurrentDate, m.Tasks); err != nil {
		m.Error = err
	}
}
