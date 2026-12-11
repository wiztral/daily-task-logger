package tui

import (
	"fmt"
	"io"

	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/wiztral/daily-task-logger/internal/storage"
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
		case "up", "ctrl+p", "ctrl+k":
			m.LinkList.CursorUp()
			return m, nil
		case "down", "ctrl+n", "ctrl+j":
			m.LinkList.CursorDown()
			return m, nil
		case "tab", "shift+tab":
			return m, nil
		case "enter":
			if item, ok := m.LinkList.SelectedItem().(linkItem); ok {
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
	m.mutateDay(func(d *day) bool {
		switch m.LinkIntent {
		case IntentAttach:
			task := d.selected()
			if task == nil {
				return false
			}
			task.URL = link.URL
		default:
			d.tasks = append(d.tasks, link.NewTask())
		}
		return true
	})
}

// startLinkSearch enters link-search mode with the given intent, with the
// list already in filtering mode so typing narrows it immediately. If the
// links cannot be loaded it stays in the current mode and sets Err.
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

// loadLinksIntoList fills LinkList from the current workspace's links,
// showing any malformed-line warnings in Err. On failure it sets Err and
// returns false.
func (m *Model) loadLinksIntoList() bool {
	links, warnings, err := m.Store.ReadLinks()
	if err != nil {
		m.Err = err
		return false
	}
	m.setLinkWarnings(warnings)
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

// submitLinkTitle keeps val as the new link's title and moves on to
// ModeAddLinkURL.
func (m *Model) submitLinkTitle(val string) tea.Cmd {
	m.NewLinkTitle = val
	return m.beginInput(ModeAddLinkURL, "")
}

// submitLinkURL validates val (see normalizeURL) and saves the new link. On
// invalid input it shows the error and keeps the URL input open.
func (m *Model) submitLinkURL(val string) tea.Cmd {
	linkURL, err := normalizeURL(val)
	if err != nil {
		m.Err = err
		m.Mode = ModeAddLinkURL
		return nil
	}
	if err := m.Store.AddLink(storage.Link{Title: m.NewLinkTitle, URL: linkURL}); err != nil {
		m.Err = err
	}
	return nil
}
