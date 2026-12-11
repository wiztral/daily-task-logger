package tui

import (
	"daily-task-logger/internal/storage"
	"fmt"
	"io"

	"github.com/charmbracelet/bubbles/list"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

// linkItem adapts a storage.Link to a list item.
type linkItem struct {
	link storage.Link
}

func (i linkItem) Title() string       { return i.link.Title }
func (i linkItem) Description() string { return i.link.URL }
func (i linkItem) FilterValue() string { return i.link.Title + " " + i.link.URL }

// linkDelegate renders each link as one "title (url)" line.
type linkDelegate struct{}

func (d linkDelegate) Height() int                               { return 1 }
func (d linkDelegate) Spacing() int                              { return 0 }
func (d linkDelegate) Update(msg tea.Msg, m *list.Model) tea.Cmd { return nil }
func (d linkDelegate) Render(w io.Writer, m list.Model, index int, listItem list.Item) {
	item, ok := listItem.(linkItem)
	if !ok {
		return
	}

	str := fmt.Sprintf("%s (%s)", item.link.Title, item.link.URL)
	render := NormalStyle.Render
	cursor := " "

	if index == m.Index() {
		render = SelectedStyle.Render
		cursor = ">"
	}

	fmt.Fprintf(w, "%s %s", cursor, render(str))
}

// updateLinkSearch handles any message in ModeSearchLinks. The list stays in
// its filtering state for the whole search: navigation keys move the
// selection here, and keys the list would treat as "accept filter" (tab,
// shift+tab) are swallowed. Other keys, and all non-key messages, go to
// LinkList so typing edits the filter.
func (m Model) updateLinkSearch(msg tea.Msg) (tea.Model, tea.Cmd) {
	if keyMsg, ok := msg.(tea.KeyMsg); ok {
		switch keyMsg.String() {
		case "ctrl+c":
			return m, tea.Quit
		case "up", "ctrl+p", "ctrl+k":
			m.LinkList.CursorUp()
			return m, nil
		case "down", "ctrl+n", "ctrl+j":
			m.LinkList.CursorDown()
			return m, nil
		case "tab", "shift+tab":
			return m, nil
		case "enter":
			if item, ok := m.LinkList.SelectedItem().(linkItem); ok && m.canEdit() {
				m.useLink(item.link)
			}
			m.Mode = ModeNav
			m.LinkList.ResetFilter()
			return m, nil
		case "esc":
			m.Mode = ModeNav
			m.LinkList.ResetFilter()
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.LinkList, cmd = m.LinkList.Update(msg)
	return m, cmd
}

// useLink applies the chosen link according to LinkIntent and saves the day.
func (m *Model) useLink(link storage.Link) {
	switch m.LinkIntent {
	case IntentAttach:
		task := m.day.selected()
		if task == nil {
			return
		}
		task.URL = link.URL
	default:
		m.day.tasks = append(m.day.tasks, link.NewTask())
	}
	m.saveDay()
}

// startLinkSearch enters link-search mode with the given intent, with the
// list already in filtering mode so typing narrows it immediately. If the
// links cannot be loaded it stays in the current mode and sets Error.
func (m *Model) startLinkSearch(intent LinkIntent) {
	m.LinkList.ResetFilter()
	m.LinkList.SetFilterState(list.Filtering)
	if !m.loadLinksIntoList() {
		m.LinkList.ResetFilter()
		return
	}
	m.Mode = ModeSearchLinks
	m.LinkIntent = intent
}

// loadLinksIntoList fills LinkList from the current workspace's links. On
// failure it sets Error and returns false.
func (m *Model) loadLinksIntoList() bool {
	links, err := m.Store.LoadLinks()
	if err != nil {
		m.Error = err
		return false
	}
	items := make([]list.Item, len(links))
	for i, link := range links {
		items[i] = linkItem{link: link}
	}
	// While filtering, SetItems returns the (synchronous) filter command;
	// apply it now so the full list shows before the first keystroke.
	if cmd := m.LinkList.SetItems(items); cmd != nil {
		m.LinkList, _ = m.LinkList.Update(cmd())
	}
	return true
}

// updateAddLink handles a key in ModeAddLinkTitle and ModeAddLinkURL. Enter
// on the title moves on to the URL; enter on the URL validates it (see
// normalizeURL) and saves the new link, or shows an error and keeps the URL
// input open. Empty input cancels.
func (m Model) updateAddLink(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc":
		m.Mode = ModeNav
		return m, nil

	case "enter":
		val := m.LinkInput.Value()
		if val == "" {
			m.Mode = ModeNav
			return m, nil
		}

		switch m.Mode {
		case ModeAddLinkTitle:
			m.NewLinkTitle = val
			m.Mode = ModeAddLinkURL
			m.LinkInput.Placeholder = ""
			m.LinkInput.SetValue("")
			return m, textinput.Blink
		case ModeAddLinkURL:
			linkURL, err := normalizeURL(val)
			if err != nil {
				m.Error = err
				return m, nil
			}
			m.Mode = ModeNav
			if err := m.Store.AddLink(storage.Link{Title: m.NewLinkTitle, URL: linkURL}); err != nil {
				m.Error = err
			}
			return m, nil
		}
	}

	var cmd tea.Cmd
	m.LinkInput, cmd = m.LinkInput.Update(msg)
	return m, cmd
}
