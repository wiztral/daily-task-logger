package tui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/wiztral/daily-task-logger/internal/storage"
)

// updateInput handles a key in the input modes (every mode with an input
// in modes). Esc cancels; enter returns to ModeNav and, unless the input is
// empty, hands the value to the mode's submit handler.
func (m Model) updateInput(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	spec := modes[m.Mode]
	input := spec.input(&m)

	switch msg.String() {
	case "esc":
		m.Mode = ModeNav
		return m, nil

	case "enter":
		val := input.Value()
		m.Mode = ModeNav
		if val == "" {
			return m, nil
		}
		return m, spec.submit(&m, val)
	}

	var cmd tea.Cmd
	*input, cmd = input.Update(msg)
	return m, cmd
}

// submitAddTask appends a task described by val and saves the day.
func (m *Model) submitAddTask(val string) tea.Cmd {
	m.mutateDay(func(d *day) bool {
		d.tasks = append(d.tasks, storage.Task{Description: val})
		return true
	})
	return nil
}

// submitEditTask sets the selected task's description to val and saves the
// day.
func (m *Model) submitEditTask(val string) tea.Cmd {
	m.mutateDay(func(d *day) bool {
		task := d.selected()
		if task == nil {
			return false
		}
		task.Description = val
		return true
	})
	return nil
}

// submitEditTime applies val to the selected task's time (see
// setOrAdjustTime) and saves the day. Whitespace-only input cancels.
func (m *Model) submitEditTime(val string) tea.Cmd {
	if strings.TrimSpace(val) == "" {
		return nil
	}
	var parseErr error
	m.mutateDay(func(d *day) bool {
		parseErr = setOrAdjustTime(d.selected(), val)
		return parseErr == nil && d.selected() != nil
	})
	if parseErr != nil {
		m.Err = parseErr
	}
	return nil
}

// submitWorkspace switches to the workspace named val. It only loads;
// saving here would leave an empty log behind in the new workspace.
func (m *Model) submitWorkspace(val string) tea.Cmd {
	m.switchWorkspace(val)
	return nil
}

// setOrAdjustTime applies user time input to task: "+15m" adds, "-10min"
// subtracts (clamped at zero), and an unsigned duration such as "1h 20m"
// replaces the logged time. Invalid input returns an error and leaves the
// task unchanged. A nil task is left alone.
func setOrAdjustTime(task *storage.Task, input string) error {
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
