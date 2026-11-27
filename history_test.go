package main

import (
	"fmt"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

// msgsAt returns n messages "m0".."m{n-1}", one minute apart, oldest first.
func msgsAt(from, n int) []Message {
	base := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	out := make([]Message, 0, n)
	for i := from; i < from+n; i++ {
		out = append(out, Message{
			MsgID:     fmt.Sprintf("m%d", i),
			Timestamp: base.Add(time.Duration(i) * time.Minute).Format(time.RFC3339),
		})
	}
	return out
}

func openChat(t *testing.T, msgs []Message) model {
	t.Helper()
	m := initialModel()
	next, _ := m.update(tea.WindowSizeMsg{Width: 120, Height: 40})
	m = next.(model)
	m.openJID = "chat"
	next, _ = m.update(messagesLoadedMsg{jid: "chat", limit: msgLimit, msgs: msgs})
	return next.(model)
}

func TestLoadEarlierKeepsCursorAndStepsUp(t *testing.T) {
	m := openChat(t, msgsAt(300, 200)) // m300..m499
	m.selectedMsg = 0                  // on m300, the oldest loaded
	m.msgWindow = 400
	m.loadingOlder = true

	next, _ := m.update(messagesLoadedMsg{jid: "chat", limit: 400, msgs: msgsAt(100, 400)})
	m = next.(model)
	if got := m.openMsgs[m.selectedMsg].MsgID; got != "m299" {
		t.Errorf("selected %s, want m299 (the message just above m300)", got)
	}
	if m.loadingOlder {
		t.Error("loadingOlder still set")
	}
}

func TestStaleSmallerRefreshIgnored(t *testing.T) {
	m := openChat(t, msgsAt(100, 400))
	m.msgWindow = 400
	next, _ := m.update(messagesLoadedMsg{jid: "chat", limit: 200, msgs: msgsAt(300, 200)})
	if got := len(next.(model).openMsgs); got != 400 {
		t.Errorf("have %d messages, want 400 (smaller in-flight refresh must not shrink the window)", got)
	}
}

func TestSearchHitsOrderAndStepping(t *testing.T) {
	m := openChat(t, msgsAt(0, 50))
	m.selectedMsg = 49
	m.msgQuery = "x"
	all := msgsAt(0, 50)
	// Unordered, as FTS ranks them, plus a reaction that must be dropped.
	hits := []Message{all[30], all[10], all[45], {MsgID: "r", ReactionToID: "m10"}}

	next, _ := m.update(searchDoneMsg{jid: "chat", query: "x", hits: hits})
	m = next.(model)
	if len(m.searchHits) != 3 {
		t.Fatalf("got %d hits, want 3", len(m.searchHits))
	}
	if cur := m.openMsgs[m.selectedMsg].MsgID; cur != "m45" {
		t.Errorf("first hit %s, want m45 (newest at or before the cursor)", cur)
	}
	m.stepHit(-1) // n: older
	if cur := m.openMsgs[m.selectedMsg].MsgID; cur != "m30" {
		t.Errorf("after n: %s, want m30", cur)
	}
	m.stepHit(-1)
	m.stepHit(-1) // past the oldest: stays, with a notice
	if cur := m.openMsgs[m.selectedMsg].MsgID; cur != "m10" || m.notice == "" {
		t.Errorf("after n x3: %s notice=%q, want m10 with a notice", cur, m.notice)
	}
	m.stepHit(1) // p: newer
	if cur := m.openMsgs[m.selectedMsg].MsgID; cur != "m30" {
		t.Errorf("after p: %s, want m30", cur)
	}
}

func TestSearchJumpOutsideWindowLoads(t *testing.T) {
	m := openChat(t, msgsAt(300, 200))
	m.selectedMsg = 199
	m.msgQuery = "x"
	old := msgsAt(50, 1)[0] // m50, not loaded
	next, cmd := m.update(searchDoneMsg{jid: "chat", query: "x", hits: []Message{old}})
	m = next.(model)
	if cmd == nil || m.pendingJump != "m50" || !m.loadingOlder {
		t.Fatalf("want a load for m50; pendingJump=%q loadingOlder=%v", m.pendingJump, m.loadingOlder)
	}
	// A periodic refresh landing first must not consume the pending jump.
	next, _ = m.update(messagesLoadedMsg{jid: "chat", limit: msgLimit, msgs: msgsAt(300, 200)})
	m = next.(model)
	if m.pendingJump != "m50" {
		t.Errorf("refresh consumed the pending jump")
	}
	next, _ = m.update(messagesLoadedMsg{jid: "chat", limit: 800, target: "m50", jumpTo: "m50", msgs: msgsAt(0, 500)})
	m = next.(model)
	if cur := m.openMsgs[m.selectedMsg].MsgID; cur != "m50" {
		t.Errorf("selected %s after jump load, want m50", cur)
	}
}
