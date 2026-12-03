package main

import (
	"slices"
	"testing"

	tea "charm.land/bubbletea/v2"
)

// A refresh that reorders the chat list (e.g. after sending, which moves
// that chat to the top) must keep the cursor on the same chat, not the
// same row.
func TestChatsReloadKeepsCursorOnSameChat(t *testing.T) {
	m := initialModel()
	m.chats = []Chat{{JID: "a"}, {JID: "b"}, {JID: "c"}}
	m.cursor = 2 // on "c"
	m.openJID = "c"

	next, _ := m.update(chatsLoadedMsg{chats: []Chat{{JID: "c"}, {JID: "a"}, {JID: "b"}}})
	if got := next.(model).cursor; got != 0 {
		t.Errorf("cursor = %d, want 0 (chat c moved to the top)", got)
	}

	// A chat that disappears falls back to clamping, as before.
	next, _ = next.(model).update(chatsLoadedMsg{chats: []Chat{{JID: "a"}}})
	if got := next.(model).cursor; got != 0 {
		t.Errorf("cursor = %d, want 0 after list shrank", got)
	}
}

// alt+a must only land on chats that are actually unread: not muted ones,
// not the open chat, and not one just read whose count hasn't refreshed.
func TestStepUnreadSkipsReadMutedAndOpen(t *testing.T) {
	m := initialModel()
	m.chats = []Chat{
		{JID: "open", UnreadCount: 2},
		{JID: "muted", UnreadCount: 5, MutedUntil: -1},
		{JID: "a", UnreadCount: 1},
		{JID: "read"},
		{JID: "b", UnreadCount: 3},
	}
	m.openJID = "open"
	m.readUnread["open"] = 2 // opened earlier, via switchChat
	m.cursor = 0

	step := func() string {
		next, _ := m.stepUnreadChat()
		m = next.(model)
		return m.openJID
	}
	if got := step(); got != "a" {
		t.Fatalf("first alt+a opened %q, want a", got)
	}
	if got := step(); got != "b" {
		t.Fatalf("second alt+a opened %q, want b", got)
	}
	// "a" still reports unread (backend not refreshed yet) but was read here.
	if got := step(); got != "b" || m.notice != "no unread chats" {
		t.Fatalf("third alt+a opened %q (notice %q), want to stay on b with no-unread notice", got, m.notice)
	}

	// A new message in "a" after reading it makes it jumpable again.
	m.chats[2].UnreadCount = 2
	if got := step(); got != "a" {
		t.Fatalf("alt+a after new message opened %q, want a", got)
	}
}

// The chat-search modal lists unread chats first, muted ones included,
// each group keeping the original (newest-first) order.
func TestMatchingChatsUnreadFirst(t *testing.T) {
	chats := []Chat{
		{JID: "a", Name: "Alpha"},
		{JID: "b", Name: "Beta", UnreadCount: 2, MutedUntil: -1},
		{JID: "c", Name: "Gamma"},
		{JID: "d", Name: "Delta", UnreadCount: 1},
		{JID: "e", Name: "Echo", Unread: true},
	}
	got := ""
	for _, c := range matchingChats(chats, "") {
		got += c.JID
	}
	if got != "bdeac" {
		t.Errorf("order = %s, want bdeac", got)
	}
	got = ""
	for _, c := range matchingChats(chats, "a") { // Alpha, Beta, Gamma, Delta
		got += c.JID
	}
	if got != "bdac" {
		t.Errorf("filtered order = %s, want bdac", got)
	}
}

// The modal opens in normal mode: j/k move instead of typing, i starts
// typing a filter, esc from typing returns to normal, esc again closes.
func TestChatSearchNormalMode(t *testing.T) {
	withDefaultKeys(t)
	m := initialModel()
	m.chats = []Chat{{JID: "a", Name: "Alpha"}, {JID: "b", Name: "Beta"}, {JID: "c", Name: "Gamma"}}
	out, _ := m.Update(tea.KeyPressMsg{Code: 'g', Mod: tea.ModCtrl}) // default searchChats key
	m = out.(model)
	if !m.chatSearchOpen || !m.chatSearchNormal {
		t.Fatal("c should open the chat search in normal mode")
	}
	m = press(m, "j", "j", "k")
	if m.chatSearchSel != 1 || m.search.Value() != "" {
		t.Fatalf("j j k: sel = %d, query %q; want 1, empty", m.chatSearchSel, m.search.Value())
	}
	m = press(m, "i", "g", "a")
	if m.chatSearchNormal || m.search.Value() != "ga" {
		t.Fatalf("i then typing: normal=%v query=%q", m.chatSearchNormal, m.search.Value())
	}
	m = press(m, "esc")
	if !m.chatSearchOpen || !m.chatSearchNormal || m.search.Value() != "ga" {
		t.Fatal("esc from typing should keep the filter and return to normal mode")
	}
	m = press(m, "esc")
	if m.chatSearchOpen {
		t.Fatal("esc in normal mode should close")
	}
}

// Within each group the most recent chat comes first, even when wacli's
// own order (pinned on top) says otherwise.
func TestMatchingChatsMostRecentFirst(t *testing.T) {
	chats := []Chat{
		{JID: "pinnedOld", Pinned: true, LastMessageTS: "2026-12-01T10:00:00Z"},
		{JID: "new", LastMessageTS: "2026-12-03T10:00:00Z"},
		{JID: "mid", LastMessageTS: "2026-12-02T10:00:00Z"},
		{JID: "unreadOld", UnreadCount: 1, LastMessageTS: "2026-11-01T10:00:00Z"},
		{JID: "unreadNew", UnreadCount: 1, LastMessageTS: "2026-12-03T09:00:00Z"},
	}
	var got []string
	for _, c := range matchingChats(chats, "") {
		got = append(got, c.JID)
	}
	want := []string{"unreadNew", "unreadOld", "new", "mid", "pinnedOld"}
	if !slices.Equal(got, want) {
		t.Errorf("order = %v, want %v", got, want)
	}
}
