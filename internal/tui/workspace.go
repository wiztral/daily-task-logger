package tui

import (
	"errors"

	"daily-task-logger/internal/storage"
)

// switchWorkspace makes name the current workspace and loads the current
// day from it. It never writes a daily log. Errors (including an invalid
// name, or a switch that could not be remembered for the next start) are
// shown via Error.
func (m *Model) switchWorkspace(name string) {
	err := m.Store.SetWorkspace(name)
	if err != nil && !errors.Is(err, storage.ErrWorkspaceNotRemembered) {
		m.Error = err
		return
	}
	m.day.cursor = 0
	m.loadDay()
	if err != nil && m.Error == nil {
		m.Error = err
	}
}

// cycleWorkspace switches to the workspace delta places away from the
// current one in ListWorkspaces order, wrapping around at either end. It
// does nothing if the current workspace is not listed.
func (m *Model) cycleWorkspace(delta int) {
	workspaces, err := m.Store.ListWorkspaces()
	if err != nil {
		m.Error = err
		return
	}
	n := len(workspaces)
	for i, name := range workspaces {
		if name == m.Store.Workspace() {
			m.switchWorkspace(workspaces[((i+delta)%n+n)%n])
			return
		}
	}
}
