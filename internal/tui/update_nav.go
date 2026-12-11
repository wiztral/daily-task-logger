package tui

import (
	"runtime"

	tea "github.com/charmbracelet/bubbletea"
)

// updateNav handles a key in ModeNav.
func (m Model) updateNav(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q":
		return m, tea.Quit

	case "j", "down":
		m.day.moveCursor(1)

	case "J", "shift+down":
		m.moveTask(1)

	case "k", "up":
		m.day.moveCursor(-1)

	case "K", "shift+up":
		m.moveTask(-1)

	case "h", "left":
		m.shiftDay(-1)

	case "l", "right":
		m.shiftDay(1)

	case "o":
		if !m.canEdit() {
			return m, nil
		}
		return m, m.beginInput(ModeAddTask, "")

	case "i":
		if task := m.day.selected(); task != nil {
			return m, m.beginInput(ModeEditTask, task.Description)
		}

	case "t":
		if m.day.selected() != nil {
			return m, m.beginInput(ModeEditTime, "")
		}

	case "enter":
		m.mutateDay(func(d *day) bool {
			task := d.selected()
			if task == nil {
				return false
			}
			task.Done = !task.Done
			return true
		})

	case "d":
		m.mutateDay((*day).removeSelected)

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
				m.Err = err
			}
		}

	case "w":
		return m, m.beginInput(ModeWorkspace, m.Store.Workspace())

	case "a":
		return m, m.beginInput(ModeAddLinkTitle, "")

	case "L":
		return m, m.editLinks(runtime.GOOS)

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
				m.Err = err
			}
		}

	case "[":
		m.cycleWorkspace(-1)

	case "]":
		m.cycleWorkspace(1)
	}
	return m, nil
}

// moveTask swaps the selected task with the one delta places away and
// saves the day if it moved.
func (m *Model) moveTask(delta int) {
	m.mutateDay(func(d *day) bool { return d.swap(delta) })
}

// shiftDay loads and shows the log delta days away with the first task
// selected.
func (m *Model) shiftDay(delta int) {
	m.day.date = m.day.date.AddDate(0, 0, delta)
	m.day.cursor = 0
	m.loadDay()
}
