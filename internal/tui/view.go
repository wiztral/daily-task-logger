package tui

import (
	"daily-task-logger/internal/storage"
	"fmt"
	"strings"
)

func (m Model) View() string {
	if m.Mode == ModeSearchLinks {
		v := m.LinkList.View() + "\n" + HelpStyle.Render(m.getHelpText())
		if e := m.errorLine(); e != "" {
			v += "\n" + e
		}
		return v
	}

	var s strings.Builder

	// Header
	header := HeaderStyle.Render(fmt.Sprintf("%s | %s | Total Time: %s",
		strings.ToUpper(m.Store.Workspace()),
		m.CurrentDate.Format("Monday, Jan 2, 2006"),
		storage.FormatMinutes(m.GetTotalTime())))
	s.WriteString(header + "\n")

	// Nav Hints (Top)
	s.WriteString(HelpStyle.Render(m.getHelpText()) + "\n")

	// Tasks
	if len(m.Tasks) == 0 {
		s.WriteString("  No tasks for this day.\n")
	} else {
		for i, task := range m.Tasks {
			cursor := " "
			style := NormalStyle
			if m.Cursor == i {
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
	if m.Mode != ModeNav {
		s.WriteString("\n" + InputPromptStyle.Render(m.getInputPrompt()) + "\n")
		if m.Mode == ModeAddLinkTitle || m.Mode == ModeAddLinkURL {
			s.WriteString(m.LinkInput.View() + "\n")
		} else {
			s.WriteString(m.TextInput.View() + "\n")
		}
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
	case m.LoadErr != nil:
		return ErrorStyle.Render("Read-only: " + m.LoadErr.Error())
	}
	return ""
}

// getHelpText returns the key hints for the current mode. They mirror the
// Shortcuts table in the README.
func (m Model) getHelpText() string {
	if m.Mode == ModeSearchLinks {
		return "type: filter • ctrl+p/ctrl+n: up/down • enter: select • esc: cancel"
	}
	return strings.Join([]string{
		"j/k: cursor • J/K: move task • g/G: top/bottom • h/l: day • w: workspace • [/]: cycle",
		"o: add • i: edit • d: delete • t: time • enter: toggle done • y: roll over to next day",
		"a: add link • s: attach link • S: task from link • v: open link • q: quit",
	}, "\n")
}

func (m Model) getInputPrompt() string {
	switch m.Mode {
	case ModeAddTask:
		return "Add Task:"
	case ModeEditTask:
		return "Edit Task:"
	case ModeEditTime:
		return "Edit Time (+15m or 1h):"
	case ModeWorkspace:
		return "Switch Workspace (type name):"
	case ModeAddLinkTitle:
		return "Add Link Title:"
	case ModeAddLinkURL:
		return "Add Link URL:"
	default:
		return ""
	}
}

func (m Model) getFooter() string {
	if m.Mode == ModeNav {
		return ""
	}

	return fmt.Sprintf("\n%s", StatusInputStyle.Render("INPUT"))
}

func (m Model) getTotalTime() int {
	total := 0
	for _, t := range m.Tasks {
		total += t.TimeMinutes
	}
	return total
}
