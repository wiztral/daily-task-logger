package tui

import (
	"errors"
	"fmt"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// updateNav handles a key in ModeNav.
func (m Model) updateNav(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c":
		return m, tea.Quit

	case "j", "down":
		if m.Cursor < len(m.Tasks)-1 {
			m.Cursor++
		}

	case "J", "shift+down":
		if m.Cursor < len(m.Tasks)-1 {
			m.Tasks[m.Cursor], m.Tasks[m.Cursor+1] = m.Tasks[m.Cursor+1], m.Tasks[m.Cursor]
			m.Cursor++
			m.saveDay()
		}

	case "k", "up":
		if m.Cursor > 0 {
			m.Cursor--
		}

	case "K", "shift+up":
		if m.Cursor > 0 {
			m.Tasks[m.Cursor], m.Tasks[m.Cursor-1] = m.Tasks[m.Cursor-1], m.Tasks[m.Cursor]
			m.Cursor--
			m.saveDay()
		}

	case "h", "left":
		m.CurrentDate = m.CurrentDate.AddDate(0, 0, -1)
		m.loadDay()
		m.Cursor = 0

	case "l", "right":
		m.CurrentDate = m.CurrentDate.AddDate(0, 0, 1)
		m.loadDay()
		m.Cursor = 0

	case "o":
		if !m.canEdit() {
			return m, nil
		}
		m.Mode = ModeAddTask
		m.TextInput.Placeholder = ""
		m.TextInput.SetValue("")
		return m, textinput.Blink

	case "i":
		if len(m.Tasks) > 0 {
			m.Mode = ModeEditTask
			m.TextInput.SetValue(m.Tasks[m.Cursor].Description)
			return m, textinput.Blink
		}

	case "t":
		if len(m.Tasks) > 0 {
			m.Mode = ModeEditTime
			m.TextInput.Placeholder = ""
			m.TextInput.SetValue("")
			return m, textinput.Blink
		}

	case "enter":
		if len(m.Tasks) > 0 {
			m.Tasks[m.Cursor].Done = !m.Tasks[m.Cursor].Done
			m.saveDay()
		}

	case "d":
		if len(m.Tasks) > 0 {
			m.Tasks = append(m.Tasks[:m.Cursor], m.Tasks[m.Cursor+1:]...)
			if m.Cursor >= len(m.Tasks) && m.Cursor > 0 {
				m.Cursor--
			}
			m.saveDay()
		}

	case "g":
		m.Cursor = 0

	case "G":
		if len(m.Tasks) > 0 {
			m.Cursor = len(m.Tasks) - 1
		}

	case "y":
		if len(m.Tasks) > 0 {
			m.rollOverSelected()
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
		if len(m.Tasks) > 0 {
			m.startLinkSearch(IntentAttach)
		}

	case "S":
		if m.canEdit() {
			m.startLinkSearch(IntentCreate)
		}

	case "v":
		if len(m.Tasks) > 0 && m.Tasks[m.Cursor].URL != "" {
			if err := openURL(m.Tasks[m.Cursor].URL); err != nil {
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

// rollOverSelected copies the selected unfinished task to the next day, with
// its time reset. It refuses done tasks, does not add a task tomorrow already
// has (same description and URL), and never saves over a log it could not
// read. Outcomes other than a successful copy are reported via Error.
func (m *Model) rollOverSelected() {
	task := m.Tasks[m.Cursor]
	if task.Done {
		m.Error = errors.New("task is already done; only unfinished tasks are rolled over")
		return
	}

	tomorrow := m.CurrentDate.AddDate(0, 0, 1)
	tomorrowTasks, err := m.Store.LoadDay(tomorrow)
	if err != nil {
		// Never overwrite a log we could not read.
		m.Error = err
		return
	}
	for _, t := range tomorrowTasks {
		if t.Description == task.Description && t.URL == task.URL {
			m.Error = fmt.Errorf("task was already rolled over to %s", tomorrow.Format("Mon, Jan 2"))
			return
		}
	}

	task.Done = false
	task.TimeMinutes = 0
	tomorrowTasks = append(tomorrowTasks, task)
	if err := m.Store.SaveDay(tomorrow, tomorrowTasks); err != nil {
		m.Error = err
	}
}
