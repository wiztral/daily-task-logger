package tui

import (
	"time"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// updateNav handles a key in ModeNav.
func (m Model) updateNav(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "j", "down":
		m.day.moveCursor(1)

	case "J", "shift+down":
		if m.day.swap(1) {
			m.saveDay()
		}

	case "k", "up":
		m.day.moveCursor(-1)

	case "K", "shift+up":
		if m.day.swap(-1) {
			m.saveDay()
		}

	case "h", "left":
		m.showDay(m.day.date.AddDate(0, 0, -1))

	case "l", "right":
		m.showDay(m.day.date.AddDate(0, 0, 1))

	case "o":
		if !m.canEdit() {
			return m, nil
		}
		m.Mode = ModeAddTask
		m.TextInput.Placeholder = ""
		m.TextInput.SetValue("")
		return m, textinput.Blink

	case "i":
		if task := m.day.selected(); task != nil {
			m.Mode = ModeEditTask
			m.TextInput.SetValue(task.Description)
			return m, textinput.Blink
		}

	case "t":
		if m.day.selected() != nil {
			m.Mode = ModeEditTime
			m.TextInput.Placeholder = ""
			m.TextInput.SetValue("")
			return m, textinput.Blink
		}

	case "enter":
		if task := m.day.selected(); task != nil {
			task.Done = !task.Done
			m.saveDay()
		}

	case "d":
		if m.day.removeSelected() {
			m.saveDay()
		}

	case "g":
		m.day.cursor = 0

	case "G":
		m.day.cursor = len(m.day.tasks) - 1
		m.day.clampCursor()

	case "y":
		if task := m.day.selected(); task != nil {
			// Store.RollOver's errors (done, already rolled over, unreadable
			// next day) are shown as they are.
			if err := m.Store.RollOver(m.day.date, *task); err != nil {
				m.Error = err
			}
		}

	case "w":
		m.Mode = ModeWorkspace
		m.TextInput.Placeholder = ""
		m.TextInput.SetValue(m.Store.Workspace())
		return m, textinput.Blink

	case "a":
		m.Mode = ModeAddLinkTitle
		m.LinkInput.Placeholder = ""
		m.LinkInput.SetValue("")
		return m, textinput.Blink

	case "s":
		if m.day.selected() != nil {
			m.startLinkSearch(IntentAttach)
		}

	case "S":
		if m.canEdit() {
			m.startLinkSearch(IntentCreate)
		}

	case "v":
		if task := m.day.selected(); task != nil && task.URL != "" {
			if err := openURL(task.URL); err != nil {
				m.Error = err
			}
		}

	case "[":
		m.cycleWorkspace(-1)

	case "]":
		m.cycleWorkspace(1)
	}
	return m, nil
}

// showDay loads and shows date's log with the first task selected.
func (m *Model) showDay(date time.Time) {
	m.day.date = date
	m.day.cursor = 0
	m.loadDay()
}
