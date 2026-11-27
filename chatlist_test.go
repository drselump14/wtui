package main

import "testing"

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
