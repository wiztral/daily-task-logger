package tui

import (
	"time"

	"github.com/wiztral/daily-task-logger/internal/storage"
)

// day is the log of one date as shown in the TUI: its tasks, the selected
// task and whether the log could be read.
type day struct {
	// date is the day being shown.
	date time.Time
	// tasks are the tasks of date.
	tasks []storage.Task
	// cursor is the index of the selected task.
	cursor int
	// loadErr is set when the log for date could not be read. While set,
	// the day is read-only so a save cannot overwrite the unreadable file.
	loadErr error
}

// selected returns the selected task, or nil if there are no tasks.
func (d *day) selected() *storage.Task {
	if d.cursor < 0 || d.cursor >= len(d.tasks) {
		return nil
	}
	return &d.tasks[d.cursor]
}

// moveCursor moves the cursor delta places, stopping at the first and last
// task.
func (d *day) moveCursor(delta int) {
	d.cursor += delta
	d.clampCursor()
}

// clampCursor keeps the cursor on a task, or at 0 when there are none.
func (d *day) clampCursor() {
	d.cursor = max(min(d.cursor, len(d.tasks)-1), 0)
}

// swap moves the selected task delta places (1 down, -1 up), keeping it
// selected. It reports whether the task moved; it does not move past either
// end.
func (d *day) swap(delta int) bool {
	j := d.cursor + delta
	if d.selected() == nil || j < 0 || j >= len(d.tasks) {
		return false
	}
	d.tasks[d.cursor], d.tasks[j] = d.tasks[j], d.tasks[d.cursor]
	d.cursor = j
	return true
}

// removeSelected deletes the selected task, keeping the cursor on a task.
// It reports whether a task was removed.
func (d *day) removeSelected() bool {
	if d.selected() == nil {
		return false
	}
	d.tasks = append(d.tasks[:d.cursor], d.tasks[d.cursor+1:]...)
	d.clampCursor()
	return true
}

// totalMinutes returns the minutes logged across all tasks.
func (d day) totalMinutes() int {
	total := 0
	for _, t := range d.tasks {
		total += t.TimeMinutes
	}
	return total
}
