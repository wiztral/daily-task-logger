package tui

import (
	"daily-task-logger/internal/storage"
	"fmt"
	"time"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
)

// Mode is the TUI's current interaction mode; it decides how keys are
// handled and what the View shows.
type Mode int

const (
	// ModeNav is the default mode: moving around and acting on tasks.
	ModeNav Mode = iota
	// ModeAddTask reads the description of a new task.
	ModeAddTask
	// ModeEditTask reads a new description for the selected task.
	ModeEditTask
	// ModeEditTime reads a time to set on, or add to/subtract from, the selected task.
	ModeEditTime
	// ModeWorkspace reads the name of the workspace to switch to.
	ModeWorkspace
	// ModeSearchLinks shows the filterable list of saved links.
	ModeSearchLinks
	// ModeAddLinkTitle reads the title of a new saved link.
	ModeAddLinkTitle
	// ModeAddLinkURL reads the URL of a new saved link.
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

// Model is the Bubbletea model for the daily task log of one day in the
// store's current workspace.
type Model struct {
	// Store reads and writes logs and links.
	Store *storage.Store
	// CurrentDate is the day being shown.
	CurrentDate time.Time
	// Tasks are the tasks of CurrentDate.
	Tasks []storage.Task
	// Cursor is the index of the selected task.
	Cursor int
	// Mode is the current interaction mode.
	Mode Mode
	// TextInput reads task, time and workspace input.
	TextInput textinput.Model
	// LinkList is the filterable list shown in ModeSearchLinks.
	LinkList list.Model
	// LinkInput reads the title and URL of a new link.
	LinkInput textinput.Model
	// LinkIntent is what choosing a link in ModeSearchLinks does.
	LinkIntent LinkIntent
	// NewLinkTitle holds the title entered in ModeAddLinkTitle until the
	// URL is entered.
	NewLinkTitle string
	// Error is the last storage or input error, shown in the View. It is
	// cleared on the next keypress.
	Error error
	// LoadErr is set when the log for CurrentDate could not be read. While
	// set, the day is read-only so a save cannot overwrite the unreadable file.
	LoadErr error
	// Width and Height are the terminal size.
	Width  int
	Height int
}

// NewModel returns a Model showing today's log from s's current workspace.
func NewModel(s *storage.Store) Model {
	textInput := textinput.New()
	textInput.Focus()
	textInput.PlaceholderStyle = PlaceholderStyle

	linkInput := textinput.New()
	linkInput.Focus()
	linkInput.PlaceholderStyle = PlaceholderStyle

	linkList := list.New([]list.Item{}, linkDelegate{}, 0, 0)
	linkList.Title = "Search Links"
	linkList.SetShowStatusBar(false)
	// q must type into the filter, never quit; ctrl+c is handled in Update.
	linkList.DisableQuitKeybindings()

	linkList.KeyMap.CursorUp = key.NewBinding(
		key.WithKeys("up", "k", "ctrl+p"),
		key.WithHelp("↑/k/ctrl+p", "up"),
	)
	linkList.KeyMap.CursorDown = key.NewBinding(
		key.WithKeys("down", "j", "ctrl+n"),
		key.WithHelp("↓/j/ctrl+n", "down"),
	)

	m := Model{
		Store:       s,
		CurrentDate: time.Now(),
		Mode:        ModeNav,
		TextInput:   textInput,
		LinkInput:   linkInput,
		LinkList:    linkList,
	}
	m.loadDay()
	return m
}

// GetTotalTime returns the minutes logged across all tasks of the day.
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
