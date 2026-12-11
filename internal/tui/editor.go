package tui

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
)

// editorDoneMsg is sent when the editor started by editLinks exits.
type editorDoneMsg struct{ err error }

// editorCommand returns the editor command line from $VISUAL, then $EDITOR,
// then notepad on Windows and vi elsewhere. A command line may carry
// arguments ("code --wait"); double quotes group a word with spaces.
func editorCommand(goos string, getenv func(string) string) []string {
	for _, key := range []string{"VISUAL", "EDITOR"} {
		if args := splitCommandLine(getenv(key)); len(args) > 0 {
			return args
		}
	}
	if goos == "windows" {
		return []string{"notepad"}
	}
	return []string{"vi"}
}

// splitCommandLine splits s at whitespace outside double quotes and drops
// the quotes.
func splitCommandLine(s string) []string {
	var args []string
	var cur strings.Builder
	inQuotes, inWord := false, false
	for _, r := range s {
		switch {
		case r == '"':
			inQuotes = !inQuotes
			inWord = true
		case (r == ' ' || r == '\t') && !inQuotes:
			if inWord {
				args = append(args, cur.String())
				cur.Reset()
				inWord = false
			}
		default:
			cur.WriteRune(r)
			inWord = true
		}
	}
	if inWord {
		args = append(args, cur.String())
	}
	return args
}

// editLinks opens the current workspace's links file in the editor,
// creating it first if missing. The TUI is suspended until the editor
// exits; editorDoneMsg then reloads the links (see linksEdited).
func (m *Model) editLinks(goos string) tea.Cmd {
	if err := m.Store.EnsureLinksFile(); err != nil {
		m.Err = err
		return nil
	}
	args := editorCommand(goos, os.Getenv)
	args = append(args, m.Store.LinksPath())
	cmd := exec.Command(args[0], args[1:]...)
	return tea.ExecProcess(cmd, func(err error) tea.Msg { return editorDoneMsg{err: err} })
}

// linksEdited handles the editor exiting: it reports an editor failure, or
// re-reads the links file and shows any malformed-line warnings.
func (m *Model) linksEdited(msg editorDoneMsg) {
	if msg.err != nil {
		m.Err = fmt.Errorf("editor: %w", msg.err)
		return
	}
	_, warnings, err := m.Store.ReadLinks()
	if err != nil {
		m.Err = err
		return
	}
	m.setLinkWarnings(warnings)
}

// setLinkWarnings shows the first links-file warning, with a count of the
// rest, as the current error line.
func (m *Model) setLinkWarnings(warnings []string) {
	switch len(warnings) {
	case 0:
		return
	case 1:
		m.Err = errors.New(warnings[0])
	default:
		m.Err = fmt.Errorf("%s (and %d more)", warnings[0], len(warnings)-1)
	}
}
