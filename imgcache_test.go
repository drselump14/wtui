package main

import (
	"errors"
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
