package tui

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

// cycleWorkspace switches to the workspace delta places away from the
// current one in ListWorkspaces order, wrapping around at either end. It
// does nothing if the current workspace is not listed.
func (m *Model) cycleWorkspace(delta int) {
	workspaces := m.Store.ListWorkspaces()
	n := len(workspaces)
	for i, name := range workspaces {
		if name == m.Store.Workspace() {
			m.switchWorkspace(workspaces[((i+delta)%n+n)%n])
			return
		}
	}
}
