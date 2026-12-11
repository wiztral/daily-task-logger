package tui

import (
	"daily-task-logger/internal/storage"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// updateInput handles a key in the TextInput modes (ModeAddTask,
// ModeEditTask, ModeEditTime, ModeWorkspace).
func (m Model) updateInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.Mode = ModeNav
		return m, nil

	case "enter":
		m.submitInput(m.TextInput.Value())
		return m, nil
	}

	var cmd tea.Cmd
	m.TextInput, cmd = m.TextInput.Update(msg)
	return m, cmd
}

// submitInput applies the entered value for the current input mode and
// returns to ModeNav. Empty input cancels, except in ModeEditTime where
// whitespace-only input also cancels.
func (m *Model) submitInput(val string) {
	mode := m.Mode
	m.Mode = ModeNav

	if val == "" && mode != ModeEditTime {
		return
	}
	if mode == ModeWorkspace {
		// Switching workspace only loads; saving here would leave an
		// empty log behind in the new workspace.
		m.switchWorkspace(val)
		return
	}
	if !m.canEdit() {
		return
	}

	switch mode {
	case ModeAddTask:
		m.day.tasks = append(m.day.tasks, storage.Task{Description: val})
	case ModeEditTask:
		task := m.day.selected()
		if task == nil {
			return
		}
		task.Description = val
	case ModeEditTime:
		if strings.TrimSpace(val) == "" {
			return
		}
		if err := m.setOrAdjustTime(val); err != nil {
			m.Error = err
			return
		}
	}
	m.saveDay()
}

// setOrAdjustTime applies user time input to the selected task: "+15m" adds,
// "-10min" subtracts (clamped at zero), and an unsigned duration such as
// "1h 20m" replaces the logged time. Invalid input returns an error and
// leaves the task unchanged.
func (m *Model) setOrAdjustTime(input string) error {
	task := m.day.selected()
	if task == nil {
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
