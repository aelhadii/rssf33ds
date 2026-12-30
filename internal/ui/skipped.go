package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/bubbles/key"
	"github.com/charmbracelet/bubbles/list"
	tea "github.com/charmbracelet/bubbletea"

	"github.com/aelhadii/rssf33ds/internal/content"
)

type skippedItem struct{ feedItem }

func (i skippedItem) Title() string {
	return fmt.Sprintf("%s · last tried %s", i.f.Name, i.st.lastTried.Local().Format("Jan 2 15:04:05"))
}

func (i skippedItem) Description() string {
	reason := "Retrying…"
	if !i.st.loading && i.st.err != nil {
		reason = strings.Join(strings.Fields(content.Sanitize(i.st.err.Error())), " ")
	}
	return i.f.URL + "\n" + reason
}

func newSkippedList() list.Model {
	l := newList(nil, "Skipped feeds", "feed", "feeds")
	d := newDelegate()
	d.SetHeight(3)
	l.SetDelegate(d)
	l.SetFilteringEnabled(false)
	l.AdditionalFullHelpKeys = nil
	l.AdditionalShortHelpKeys = func() []key.Binding {
		return []key.Binding{
			key.NewBinding(key.WithKeys("enter", "r"), key.WithHelp("enter/r", "retry")),
			key.NewBinding(key.WithKeys("q", "esc"), key.WithHelp("q/esc", "back")),
		}
	}
	return l
}

// Keep the same feed selected when a different feed fails or recovers.
func (m *Model) syncSkipped(items []list.Item) {
	cur, _ := m.skipped.SelectedItem().(skippedItem)
	idx := m.skipped.Index()
	m.skipped.SetItems(items)
	m.feeds.Title = feedsTitle
	if len(items) == 0 {
		if m.view == skippedView {
			m.view = feedsView
		}
		return
	}
	m.feeds.Title = fmt.Sprintf("rssf33ds · %d skipped · ! to view", len(items))
	for i, item := range items {
		if item.(skippedItem).f.URL == cur.f.URL {
			idx = i
			break
		}
	}
	m.skipped.Select(min(idx, len(items)-1))
}

func (m Model) updateSkipped(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q", "backspace":
		m.view = feedsView
		return m, nil
	case "enter", "r":
		if it, ok := m.skipped.SelectedItem().(skippedItem); ok {
			return m.refresh(it.f)
		}
		return m, nil
	}
	var cmd tea.Cmd
	m.skipped, cmd = m.skipped.Update(msg)
	return m, cmd
}
