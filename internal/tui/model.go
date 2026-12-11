package tui

import (
	"fmt"
	"slices"
	"time"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"

	"github.com/wiztral/daily-task-logger/internal/storage"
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
	// startWorkspace is the workspace current when the Model was created.
	// It stays in the [/] cycle even if it never gets a directory.
	startWorkspace string
	// day is the day being shown, its tasks and the selected task.
	day day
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
	// Err is the last storage or input error, shown in the View. It is
	// cleared on the next keypress.
	Err error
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
	// The help line from modeText is the only key help shown, and
	// updateLinkSearch handles all navigation keys itself.
	linkList.SetShowStatusBar(false)
	linkList.SetShowHelp(false)
	// q must type into the filter, never quit; ctrl+c is handled in Update.
	linkList.DisableQuitKeybindings()

	m := Model{
		Store:          s,
		startWorkspace: s.Workspace(),
		day:            day{date: time.Now()},
		Mode:           ModeNav,
		TextInput:      textInput,
		LinkInput:      linkInput,
		LinkList:       linkList,
	}
	m.loadDay()
	m.migrateLinks()
	return m
}

// migrateLinks converts the current workspace's legacy links.json to
// links.md (see Store.MigrateLinks), so external tools find links.md as soon
// as a workspace has been opened. A failure is shown in Err unless another
// error is already shown.
func (m *Model) migrateLinks() {
	if err := m.Store.MigrateLinks(); err != nil && m.Err == nil {
		m.Err = err
	}
}

// loadDay replaces the day's tasks with the log for its date in the current
// workspace and keeps the cursor on a task. If the log cannot be read, the
// tasks are emptied, the day is marked read-only (loadErr) and the error is
// shown.
func (m *Model) loadDay() {
	tasks, err := m.Store.LoadDay(m.day.date)
	if err != nil {
		m.day.tasks = []storage.Task{}
		m.day.loadErr = err
		m.Err = err
	} else {
		m.day.tasks = tasks
		m.day.loadErr = nil
	}
	m.day.clampCursor()
}

// canEdit reports whether the current day may be modified. It sets Err
// when the day is read-only because its log could not be read.
func (m *Model) canEdit() bool {
	if m.day.loadErr != nil {
		m.Err = fmt.Errorf("day is read-only because its log could not be read: %w", m.day.loadErr)
		return false
	}
	return true
}

// mutateDay applies change to the day and writes the day's tasks to its log
// in the current workspace, as one transaction: change reports whether it
// changed anything, and if it did not, or the save fails, the tasks and
// cursor are restored to what they were before, so the UI never shows
// changes that are not on disk. A failed save is returned and left in Err.
// It refuses to change a day that failed to load, so an unreadable log is
// never overwritten with an empty or partial task list.
func (m *Model) mutateDay(change func(d *day) bool) error {
	if !m.canEdit() {
		return m.Err
	}
	// change may modify tasks in place (swap, removeSelected), so keep a
	// copy rather than the slice itself.
	tasks, cursor := slices.Clone(m.day.tasks), m.day.cursor
	restore := func() {
		m.day.tasks, m.day.cursor = tasks, cursor
	}
	if !change(&m.day) {
		restore()
		return nil
	}
	if err := m.Store.SaveDay(m.day.date, m.day.tasks); err != nil {
		restore()
		m.Err = err
		return err
	}
	return nil
}
