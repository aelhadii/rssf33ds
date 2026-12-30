package ui

import (
	"errors"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestInspectAndRetrySkipped(t *testing.T) {
	alpha, beta := testFeeds[0].URL, testFeeds[1].URL
	failure := feedLoadedMsg{url: alpha, err: errors.New("\x1b[31moffline\x1b[0m\ntry later")}
	m, _ := send(t, newTestModel(t), failure)
	if !strings.Contains(m.feeds.Title, "1 skipped") || !strings.Contains(m.feeds.Title, "!") {
		t.Fatalf("no persistent hint in %q", m.feeds.Title)
	}
	m, _ = send(t, m, runes("!"))
	v := m.View()
	for _, want := range []string{"Alpha", alpha, "offline try later", "last tried"} {
		if !strings.Contains(v, want) {
			t.Fatalf("missing %q in %q", want, v)
		}
	}
	if strings.Contains(v, "\x1b[31moffline") {
		t.Fatal("terminal controls from the error reached the view")
	}

	m, cmd := send(t, m, enter)
	if cmd == nil || !m.states[alpha].loading || m.states[beta].loading {
		t.Fatal("enter should retry only the selected feed")
	}
	m, cmd = send(t, m, runes("r"))
	if cmd != nil {
		t.Fatal("duplicate retry while loading")
	}
	m, _ = send(t, m, feedLoadedMsg{url: alpha, err: errors.New("still offline")})
	if !strings.Contains(m.View(), "still offline") {
		t.Fatal("retry did not update the error")
	}
	m, cmd = send(t, m, runes("r"))
	if cmd == nil || !m.states[alpha].loading {
		t.Fatal("r should retry after failure")
	}
	m, _ = send(t, m, loaded(alpha, "one"))
	if m.view != feedsView || len(m.feeds.Items()) != 2 || strings.Contains(m.feeds.Title, "skipped") {
		t.Fatalf("last recovery should restore the list: %q", m.View())
	}
}

func TestSkippedNavigation(t *testing.T) {
	alpha, beta := testFeeds[0].URL, testFeeds[1].URL
	m := newTestModel(t)
	m, _ = send(t, m, runes("!"))
	if m.view != feedsView {
		t.Fatal("no skipped feeds")
	}
	m, _ = send(t, m, feedLoadedMsg{url: beta, err: errors.New("unavailable")}, runes("!"))
	m, _ = send(t, m, feedLoadedMsg{url: alpha, err: errors.New("also down")})
	if !strings.Contains(m.feeds.Title, "2 skipped") || m.states[alpha].lastTried.IsZero() {
		t.Fatal("expected a count and attempt time for background failures")
	}
	m, _ = send(t, m, enter)
	if !m.states[beta].loading || m.states[alpha].loading {
		t.Fatal("the new row should not steal the selection")
	}
	m, _ = send(t, m, loaded(beta, "ok"))
	if m.view != skippedView || !strings.Contains(m.View(), "Alpha") || strings.Contains(m.View(), "Beta") {
		t.Fatal("should still show the remaining skipped feed")
	}
	for _, key := range []tea.KeyMsg{esc, runes("q")} {
		var cmd tea.Cmd
		m, cmd = send(t, m, key)
		if m.view != feedsView || isQuit(cmd) {
			t.Fatal("back should return to feeds, not quit")
		}
		m, _ = send(t, m, runes("!"))
		if m.view != skippedView {
			t.Fatal("cannot reopen skipped feeds")
		}
	}
}

func TestSkippedRespectsFilterAndCache(t *testing.T) {
	alpha, beta := testFeeds[0].URL, testFeeds[1].URL
	m, _ := send(t, newTestModel(t), loaded(alpha, "one"),
		feedLoadedMsg{url: alpha, err: errors.New("cached")},
		feedLoadedMsg{url: beta, err: errors.New("unavailable")})
	if len(m.skipped.Items()) != 1 || !strings.Contains(m.View(), "Alpha") {
		t.Fatal("feeds with cached content must stay on the main list")
	}
	m, _ = send(t, m, runes("/"), runes("!"))
	if m.view != feedsView || m.feeds.FilterValue() != "!" {
		t.Fatal("! must be typed into the active filter")
	}
}
