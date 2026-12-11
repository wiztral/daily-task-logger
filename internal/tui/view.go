package tui

import (
	"daily-task-logger/internal/storage"
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
)

// View implements tea.Model: the link list in ModeSearchLinks, otherwise
// the day's tasks with any active input below them.
func (m Model) View() string {
	switch m.Mode {
	case ModeSearchLinks:
		return m.viewLinkSearch()
	default:
		return m.viewDay()
	}
}

// viewLinkSearch renders the link list with its help and error lines.
func (m Model) viewLinkSearch() string {
	help, _ := m.modeText()
	v := m.LinkList.View() + "\n" + HelpStyle.Render(help)
	if e := m.errorLine(); e != "" {
		v += "\n" + e
	}
	return v
}

// viewDay renders the header, help, tasks, active input, errors and footer.
func (m Model) viewDay() string {
	help, prompt := m.modeText()
	var s strings.Builder

	// Header
	header := HeaderStyle.Render(fmt.Sprintf("%s | %s | Total Time: %s",
		strings.ToUpper(m.Store.Workspace()),
		m.day.date.Format("Monday, Jan 2, 2006"),
		storage.FormatMinutes(m.day.totalMinutes())))
	s.WriteString(header + "\n")

	// Nav Hints (Top)
	s.WriteString(HelpStyle.Render(help) + "\n")

	// Tasks
	if len(m.day.tasks) == 0 {
		s.WriteString("  No tasks for this day.\n")
	} else {
		for i, task := range m.day.tasks {
			cursor := " "
			style := NormalStyle
			if m.day.cursor == i {
				cursor = ">"
				style = SelectedStyle
			}

			done := "[ ]"
			if task.Done {
				done = "[x]"
			}

			desc := task.Description
			if task.URL != "" {
				desc = desc + " [↗]"
			}

			line := fmt.Sprintf("%s %s %s (Time: %s)", cursor, done, desc, storage.FormatMinutes(task.TimeMinutes))
			s.WriteString(style.Render(line) + "\n")
		}
	}

	// Input Area
	if input := m.activeInput(); input != nil {
		s.WriteString("\n" + InputPromptStyle.Render(prompt) + "\n")
		s.WriteString(input.View() + "\n")
	}

	// Errors
	if e := m.errorLine(); e != "" {
		s.WriteString("\n" + e + "\n")
	}

	// Footer (Mode Status)
	s.WriteString(FooterStyle.Render(m.getFooter()))

	return s.String()
}

// errorLine renders the current error, falling back to the persistent
// read-only notice while the current day's log is unreadable.
func (m Model) errorLine() string {
	switch {
	case m.Error != nil:
		return ErrorStyle.Render("Error: " + m.Error.Error())
	case m.day.loadErr != nil:
		return ErrorStyle.Render("Read-only: " + m.day.loadErr.Error())
	}
	return ""
}

// navHelp is the key hints shown outside link search. It mirrors the
// Shortcuts table in the README.
var navHelp = strings.Join([]string{
	"j/k ↑/↓: cursor • J/K ⇧↑/⇧↓: move task • g/G: top/bottom • h/l ←/→: day • w: workspace • [/]: cycle",
	"o: add • i: edit • d: delete • t: time • enter: toggle done • y: roll over to next day",
	"a: add link • s: attach link • S: task from link • v: open link • q: quit",
}, "\n")

// modeText returns the key hints and the input prompt for the current mode.
// The prompt is empty in modes without an input.
func (m Model) modeText() (help, prompt string) {
	switch m.Mode {
	case ModeSearchLinks:
		return "type: filter • ↑/↓ ctrl+p/ctrl+n: up/down • enter: select • esc: cancel", ""
	case ModeAddTask:
		return navHelp, "Add Task:"
	case ModeEditTask:
		return navHelp, "Edit Task:"
	case ModeEditTime:
		return navHelp, "Edit Time (1h 20m, +15m, -10m):"
	case ModeWorkspace:
		return navHelp, "Switch Workspace (type name):"
	case ModeAddLinkTitle:
		return navHelp, "Add Link Title:"
	case ModeAddLinkURL:
		return navHelp, "Add Link URL:"
	default:
		return navHelp, ""
	}
}

// activeInput returns the text input the current mode reads from, or nil
// in ModeNav and ModeSearchLinks.
func (m *Model) activeInput() *textinput.Model {
	switch m.Mode {
	case ModeNav, ModeSearchLinks:
		return nil
	case ModeAddLinkTitle, ModeAddLinkURL:
		return &m.LinkInput
	default:
		return &m.TextInput
	}
}

// getFooter renders the mode indicator shown below the tasks.
func (m Model) getFooter() string {
	if m.Mode == ModeNav {
		return ""
	}

	return fmt.Sprintf("\n%s", StatusInputStyle.Render("INPUT"))
}
