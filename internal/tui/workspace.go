package tui

import (
	"errors"
	"slices"

	"github.com/wiztral/daily-task-logger/internal/storage"
)

// switchWorkspace makes name the current workspace and loads the current
// day from it. It never writes a daily log. Errors (including an invalid
// name, or a switch that could not be remembered for the next start) are
// shown via Err.
func (m *Model) switchWorkspace(name string) {
	err := m.Store.SetWorkspace(name)
	if err != nil && !errors.Is(err, storage.ErrWorkspaceNotRemembered) {
		m.Err = err
		return
	}
	m.day.cursor = 0
	m.loadDay()
	m.migrateLinks()
	if err != nil && m.Err == nil {
		m.Err = err
	}
}

// cycleWorkspace switches to the workspace delta places away from the
// current one, wrapping around at either end. The cycle is ListWorkspaces
// plus the current and the start workspace (sorted, without duplicates), so
// a workspace without a directory yet (e.g. a fresh "default") can be
// cycled away from and back to. Cycling never creates a directory for it
// unless it is switched to and written.
func (m *Model) cycleWorkspace(delta int) {
	workspaces, err := m.Store.ListWorkspaces()
	if err != nil {
		m.Err = err
		return
	}
	current := m.Store.Workspace()
	workspaces = append(workspaces, current, m.startWorkspace)
	slices.Sort(workspaces)
	workspaces = slices.Compact(workspaces)

	n := len(workspaces)
	i := slices.Index(workspaces, current)
	next := workspaces[((i+delta)%n+n)%n]
	if next != current {
		m.switchWorkspace(next)
	}
}
