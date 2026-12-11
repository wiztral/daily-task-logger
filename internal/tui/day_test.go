package tui

import (
	"testing"

	"github.com/wiztral/daily-task-logger/internal/storage"
)

func TestDayCursorAndEdits(t *testing.T) {
	var empty day
	empty.moveCursor(1)
	if empty.cursor != 0 || empty.selected() != nil || empty.swap(1) || empty.removeSelected() {
		t.Fatalf("empty day: cursor=%d", empty.cursor)
	}

	d := day{tasks: []storage.Task{
		{Description: "a", TimeMinutes: 5},
		{Description: "b", TimeMinutes: 10},
		{Description: "c"},
	}}
	if got := d.totalMinutes(); got != 15 {
		t.Errorf("totalMinutes = %d, want 15", got)
	}
	d.moveCursor(-1)
	if d.cursor != 0 {
		t.Errorf("cursor moved above the first task: %d", d.cursor)
	}
	if !d.swap(1) || d.cursor != 1 || d.tasks[1].Description != "a" {
		t.Errorf("swap down: cursor=%d tasks=%v", d.cursor, d.tasks)
	}
	d.moveCursor(5)
	if d.cursor != 2 || d.swap(1) {
		t.Errorf("cursor/swap past the last task: cursor=%d", d.cursor)
	}
	if !d.removeSelected() || d.cursor != 1 || d.selected().Description != "a" {
		t.Errorf("remove last: cursor=%d tasks=%v", d.cursor, d.tasks)
	}
}
