package tui

import (
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// modeSpec is the static description of a Mode: what the View shows for it
// and, for input modes, which input it reads and what enter does. Adding a
// mode means adding its constant, its entry in modes and its submit handler.
type modeSpec struct {
	// help is the key hints shown in the mode.
	help string
	// prompt is shown above the input; empty in modes without an input.
	prompt string
	// input returns the text input the mode reads from; nil in modes
	// without an input.
	input func(*Model) *textinput.Model
	// submit applies a non-empty entered value. It is called with the
	// Model already back in ModeNav and may switch to another mode; the
	// returned command is passed on by Update.
	submit func(*Model, string) tea.Cmd
}

// linkSearchHelp is the key hints shown in ModeSearchLinks.
const linkSearchHelp = "type: filter • ↑/↓ ctrl+p/ctrl+n: up/down • enter: select • esc: cancel"

// modes describes every Mode. It is filled in init because the submit
// handlers reach modes again (via beginInput), which a package-level
// initializer would reject as an initialization cycle.
var modes map[Mode]modeSpec

func init() {
	modes = map[Mode]modeSpec{
		ModeNav:         {help: navHelp},
		ModeSearchLinks: {help: linkSearchHelp},
		ModeAddTask: {
			help: navHelp, prompt: "Add Task:",
			input: textInputOf, submit: (*Model).submitAddTask,
		},
		ModeEditTask: {
			help: navHelp, prompt: "Edit Task:",
			input: textInputOf, submit: (*Model).submitEditTask,
		},
		ModeEditTime: {
			help: navHelp, prompt: "Edit Time (1h 20m, +15m, -10m):",
			input: textInputOf, submit: (*Model).submitEditTime,
		},
		ModeWorkspace: {
			help: navHelp, prompt: "Switch Workspace (type name):",
			input: textInputOf, submit: (*Model).submitWorkspace,
		},
		ModeAddLinkTitle: {
			help: navHelp, prompt: "Add Link Title:",
			input: linkInputOf, submit: (*Model).submitLinkTitle,
		},
		ModeAddLinkURL: {
			help: navHelp, prompt: "Add Link URL:",
			input: linkInputOf, submit: (*Model).submitLinkURL,
		},
	}
}

func textInputOf(m *Model) *textinput.Model { return &m.TextInput }
func linkInputOf(m *Model) *textinput.Model { return &m.LinkInput }

// activeInput returns the text input the current mode reads from, or nil
// in modes without one.
func (m *Model) activeInput() *textinput.Model {
	if input := modes[m.Mode].input; input != nil {
		return input(m)
	}
	return nil
}

// beginInput switches to the input mode mode with its input set to value
// and returns the cursor blink command.
func (m *Model) beginInput(mode Mode, value string) tea.Cmd {
	m.Mode = mode
	m.activeInput().SetValue(value)
	return textinput.Blink
}
