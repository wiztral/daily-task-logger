package tui

import (
	"daily-task-logger/internal/storage"
	"errors"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

func (m Model) Init() tea.Cmd {
	return nil
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		// Leave room for the help and error lines below the list.
		m.LinkList.SetSize(msg.Width, max(msg.Height-2, 0))
	case tea.KeyMsg:
		// A keypress starts a new action; drop the previous action's error.
		m.Error = nil
	}

	if m.Mode == ModeSearchLinks {
		if keyMsg, ok := msg.(tea.KeyMsg); ok {
			if keyMsg.String() == "ctrl+c" {
				return m, tea.Quit
			} else if keyMsg.String() == "ctrl+p" {
				m.LinkList.CursorUp()
				return m, nil
			} else if keyMsg.String() == "ctrl+n" {
				m.LinkList.CursorDown()
				return m, nil
			} else if keyMsg.String() == "enter" {
				if i, ok := m.LinkList.SelectedItem().(linkItem); ok && m.canEdit() {
					if m.LinkIntent == IntentAttach {
						m.Tasks[m.Cursor].URL = i.link.URL
					} else {
						m.Tasks = append(m.Tasks, storage.Task{
							Description: i.link.Title,
							URL:         i.link.URL,
							Done:        false,
						})
					}
					m.saveDay()
				}
				m.Mode = ModeNav
				m.LinkList.ResetFilter()
				return m, nil
			} else if keyMsg.String() == "esc" {
				m.Mode = ModeNav
				m.LinkList.ResetFilter()
				return m, nil
			}
		}

		m.LinkList, cmd = m.LinkList.Update(msg)
		return m, cmd
	}

	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		if m.Mode == ModeNav {
			return m.handleNav(keyMsg)
		} else if m.Mode == ModeAddLinkTitle || m.Mode == ModeAddLinkURL {
			return m.handleAddLinkInput(keyMsg)
		}
		return m.handleInput(keyMsg)
	}

	return m, nil
}

func (m Model) handleNav(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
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
		workspaces := m.Store.ListWorkspaces()
		for i, w := range workspaces {
			if w == m.Store.Workspace() {
				newIdx := (i - 1 + len(workspaces)) % len(workspaces)
				m.switchWorkspace(workspaces[newIdx])
				break
			}
		}

	case "]":
		workspaces := m.Store.ListWorkspaces()
		for i, w := range workspaces {
			if w == m.Store.Workspace() {
				newIdx := (i + 1) % len(workspaces)
				m.switchWorkspace(workspaces[newIdx])
				break
			}
		}
	}
	return m, nil
}

// switchWorkspace makes name the current workspace and loads the current
// day from it. It never writes a daily log. Errors (including an invalid
// name) are shown via Error.
func (m *Model) switchWorkspace(name string) {
	prev := m.Store.Workspace()
	err := m.Store.SetWorkspace(name)
	if m.Store.Workspace() != prev {
		// The switch happened (possibly with a non-fatal error remembering it).
		m.loadDay()
		m.Cursor = 0
	}
	if err != nil {
		m.Error = err
	}
}

func (m Model) handleInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg.String() {
	case "esc":
		m.Mode = ModeNav
		return m, nil

	case "enter":
		val := m.TextInput.Value()
		if val == "" && m.Mode != ModeEditTime {
			m.Mode = ModeNav
			return m, nil
		}

		if m.Mode == ModeWorkspace {
			// Switching workspace only loads; saving here would leave an
			// empty log behind in the new workspace.
			m.switchWorkspace(val)
			m.Mode = ModeNav
			return m, nil
		}
		if !m.canEdit() {
			m.Mode = ModeNav
			return m, nil
		}

		switch m.Mode {
		case ModeAddTask:
			m.Tasks = append(m.Tasks, storage.Task{
				Description: val,
				Done:        false,
				TimeMinutes: 0,
			})
		case ModeEditTask:
			m.Tasks[m.Cursor].Description = val
		case ModeEditTime:
			if strings.TrimSpace(val) == "" {
				m.Mode = ModeNav
				return m, nil
			}
			if err := m.setOrAdjustTime(val); err != nil {
				m.Error = err
				m.Mode = ModeNav
				return m, nil
			}
		}

		m.saveDay()
		m.Mode = ModeNav
		return m, nil
	}

	m.TextInput, cmd = m.TextInput.Update(msg)
	return m, cmd
}

// setOrAdjustTime applies user time input to the selected task: "+15m" adds,
// "-10min" subtracts (clamped at zero), and an unsigned duration such as
// "1h 20m" replaces the logged time. Invalid input returns an error and
// leaves the task unchanged.
func (m *Model) setOrAdjustTime(input string) error {
	if len(m.Tasks) == 0 {
		return nil
	}

	input = strings.TrimSpace(input)
	sign := 0
	if rest, ok := strings.CutPrefix(input, "+"); ok {
		sign, input = 1, rest
	} else if rest, ok := strings.CutPrefix(input, "-"); ok {
		sign, input = -1, rest
	}

	duration, err := storage.ParseDuration(input)
	if err != nil {
		return err
	}

	task := &m.Tasks[m.Cursor]
	switch sign {
	case 1:
		task.TimeMinutes += duration
	case -1:
		task.TimeMinutes = max(task.TimeMinutes-duration, 0)
	default:
		task.TimeMinutes = duration
	}
	return nil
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

// startLinkSearch enters link-search mode with the given intent, with the
// list already in filtering mode so typing narrows it immediately. If the
// links cannot be loaded it stays in the current mode and sets Error.
func (m *Model) startLinkSearch(intent LinkIntent) {
	m.LinkList.ResetFilter()
	m.LinkList.SetFilterState(list.Filtering)
	if !m.loadLinksIntoList() {
		m.LinkList.ResetFilter()
		return
	}
	m.Mode = ModeSearchLinks
	m.LinkIntent = intent
}

// loadLinksIntoList fills LinkList from the current workspace's links. On
// failure it sets Error and returns false.
func (m *Model) loadLinksIntoList() bool {
	links, err := m.Store.LoadLinks()
	if err != nil {
		m.Error = err
		return false
	}
	items := make([]list.Item, len(links))
	for i, l := range links {
		items[i] = linkItem{link: l}
	}
	// While filtering, SetItems returns the (synchronous) filter command;
	// apply it now so the full list shows before the first keystroke.
	if cmd := m.LinkList.SetItems(items); cmd != nil {
		m.LinkList, _ = m.LinkList.Update(cmd())
	}
	return true
}

func (m Model) handleAddLinkInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	var cmd tea.Cmd

	switch msg.String() {
	case "esc":
		m.Mode = ModeNav
		return m, nil

	case "enter":
		val := m.LinkInput.Value()
		if val == "" {
			m.Mode = ModeNav
			return m, nil
		}

		if m.Mode == ModeAddLinkTitle {
			m.NewLinkTitle = val
			m.Mode = ModeAddLinkURL
			m.LinkInput.Placeholder = ""
			m.LinkInput.SetValue("")
			return m, textinput.Blink
		} else if m.Mode == ModeAddLinkURL {
			m.Mode = ModeNav
			links, err := m.Store.LoadLinks()
			if err != nil {
				// Never overwrite a links file we could not read.
				m.Error = err
				return m, nil
			}
			links = append(links, storage.Link{
				Title: m.NewLinkTitle,
				URL:   val,
			})
			if err := m.Store.SaveLinks(links); err != nil {
				m.Error = err
			}
			return m, nil
		}
	}

	m.LinkInput, cmd = m.LinkInput.Update(msg)
	return m, cmd
}
