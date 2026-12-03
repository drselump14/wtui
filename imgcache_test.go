package main

import (
	"errors"
	"strings"
	"testing"
	"time"
)

func TestImageLoadedStoredAfterLeavingChat(t *testing.T) {
	m := initialModel()
	m.openJID = "b@s.whatsapp.net"
	m.imgCache["x"] = &imgEntry{loading: true}
	out, _ := m.Update(imageLoadedMsg{jid: "a@s.whatsapp.net", msgID: "x", png: []byte{1}, w: 2, h: 3})
	e := out.(model).imgCache["x"]
	if e.loading || e.png == nil {
		t.Fatalf("stale result dropped: %+v", e)
	}
}

func TestImageLoadFailureBacksOff(t *testing.T) {
	m := initialModel()
	m.openJID = "a"
	m.imgCache["x"] = &imgEntry{loading: true}
	out, _ := m.Update(imageLoadedMsg{jid: "a", msgID: "x", err: errors.New("media request expired")})
	e := out.(model).imgCache["x"]
	if e.loading || e.fails != 1 || !e.retryAt.After(time.Now()) {
		t.Fatalf("want backoff after failure, got %+v", e)
	}
	out, _ = out.(model).Update(imageLoadedMsg{jid: "a", msgID: "x", png: []byte{1}})
	e = out.(model).imgCache["x"]
	if e.err != "" || e.fails != 0 || e.png == nil {
		t.Fatalf("success should clear failure: %+v", e)
	}
}

func TestImageLoadPermanentFailureGivesUp(t *testing.T) {
	m := initialModel()
	m.openJID = "a"
	m.imgCache["x"] = &imgEntry{loading: true}
	out, _ := m.Update(imageLoadedMsg{jid: "a", msgID: "x", err: errors.New("media recovery error: download: hash of media plaintext doesn't match")})
	if e := out.(model).imgCache["x"]; e.fails < imgMaxFails {
		t.Fatalf("hash mismatch should not be retried, got %+v", e)
	}
}

func TestQueueVisibleImgPlacementsOnlyNearViewport(t *testing.T) {
	m := initialModel()
	m.viewport.SetHeight(10)
	m.viewport.SetContent(strings.Repeat("x\n", 200))
	m.viewport.SetYOffset(100)
	m.imgNeeds = []imgPlacementNeed{
		{line: 5, id: 1, png: []byte{1}, cols: 4, rows: 4},   // far above
		{line: 95, id: 2, png: []byte{1}, cols: 4, rows: 4},  // within margin above
		{line: 104, id: 3, png: []byte{1}, cols: 4, rows: 4}, // on screen
		{line: 150, id: 4, png: []byte{1}, cols: 4, rows: 4}, // far below
	}
	m.queueVisibleImgPlacements()
	for id, want := range map[int]bool{1: false, 2: true, 3: true, 4: false} {
		if _, got := m.imgPlacementDims[id]; got != want {
			t.Errorf("id %d transmitted=%v, want %v", id, got, want)
		}
	}
}

func TestPrefetchWarmsRecentChatsOneAtATime(t *testing.T) {
	m := initialModel()
	m.openJID = "open"
	m.chats = []Chat{{JID: "open", LastMessageTS: "1"}, {JID: "a", LastMessageTS: "2"}, {JID: "b", LastMessageTS: "3"}}
	if !kittySupported() {
		t.Skip("prefetch only runs in kitty-capable terminals")
	}
	if m.nextPrefetch() == nil || !m.prefetchBusy {
		t.Fatal("want prefetch of chat a started")
	}
	if m.nextPrefetch() != nil {
		t.Fatal("only one chat's message list in flight at a time")
	}
	out, _ := m.Update(prefetchMsgsMsg{jid: "a", ts: "2"})
	nm := out.(model)
	if nm.prefetchSeen["a"] != "2" || !nm.prefetchBusy {
		t.Fatalf("want a marked warmed and b started: %+v %v", nm.prefetchSeen, nm.prefetchBusy)
	}
}
