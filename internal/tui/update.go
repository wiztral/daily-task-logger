package tui

import (
	tea "github.com/charmbracelet/bubbletea"
)

// Init implements tea.Model; the TUI needs no startup command.
func (m Model) Init() tea.Cmd {
	return nil
}

// Update implements tea.Model. It handles window resizes and then hands the
// message to the handler for the current mode.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.Width = msg.Width
		m.Height = msg.Height
		// Leave room for the help and error lines below the list.
		m.LinkList.SetSize(msg.Width, max(msg.Height-2, 0))
	case tea.KeyMsg:
		// ctrl+c quits from every mode, including text input and link search.
		if msg.String() == "ctrl+c" {
			return m, tea.Quit
		}
		// A keypress starts a new action; drop the previous action's error.
		m.Err = nil
	case editorDoneMsg:
		m.linksEdited(msg)
		return m, nil
	}

	if m.Mode == ModeSearchLinks {
		// The link list also consumes non-key messages (e.g. filter results).
		return m.updateLinkSearch(msg)
	}

	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}
	if m.Mode == ModeNav {
		return m.updateNav(keyMsg)
	}
	return m.updateInput(keyMsg)
}
