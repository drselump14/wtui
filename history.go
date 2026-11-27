package main

import (
	"fmt"
	"sort"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
)

// msgIndex returns the index of msgID in the open chat, or -1.
func (m model) msgIndex(msgID string) int {
	if msgID == "" {
		return -1
	}
	for i, msg := range m.openMsgs {
		if msg.MsgID == msgID {
			return i
		}
	}
	return -1
}

// loadOlder handles moving up past the oldest loaded message: load the
// next msgLimit older messages from the local store, or, once the store
// has nothing older, ask the phone for more history.
func (m *model) loadOlder() tea.Cmd {
	if m.openJID == "" || m.loadingOlder || m.backfilling {
		return nil
	}
	if !m.historyStart {
		if m.msgWindow >= maxMsgWindow {
			m.notice = fmt.Sprintf("wtui shows at most the latest %d messages of a chat", maxMsgWindow)
			return nil
		}
		m.msgWindow = min(m.msgWindow+msgLimit, maxMsgWindow)
		m.loadingOlder = true
		return loadMessages(m.openJID, m.mentionNames, m.msgWindow)
	}
	bf, ok := be.(historyBackfiller)
	if !ok {
		m.notice = "start of conversation"
		return nil
	}
	m.backfilling = true
	jid := m.openJID
	return func() tea.Msg {
		added, err := bf.BackfillHistory(jid, 100)
		return backfillDoneMsg{jid: jid, added: added, err: err}
	}
}

type backfillDoneMsg struct {
	jid   string
	added int
	err   error
}

func (m model) handleBackfillDone(msg backfillDoneMsg) (tea.Model, tea.Cmd) {
	if msg.jid != m.openJID {
		return m, nil
	}
	m.backfilling = false
	switch {
	case msg.err != nil && strings.Contains(msg.err.Error(), "store"):
		logErr(msg.err)
		m.notice = "no older messages stored on this Mac. Fetching more from your phone needs wacli sync stopped (wacli history backfill)"
	case msg.err != nil:
		m.notice = "couldn't fetch older messages from your phone: " + logErr(msg.err)
	case msg.added == 0:
		m.notice = "start of conversation (your phone has nothing older either)"
	default:
		m.historyStart = false
		m.msgWindow = min(m.msgWindow+msg.added, maxMsgWindow)
		m.loadingOlder = true
		return m, loadMessages(m.openJID, m.mentionNames, m.msgWindow)
	}
	return m, nil
}

type searchDoneMsg struct {
	jid, query string
	hits       []Message
	err        error
}

// searchHistoryCmd runs a full-history search of the open chat for query,
// if the backend supports it (nil otherwise: n/p then only walk the
// loaded messages).
func (m *model) searchHistoryCmd(query string) tea.Cmd {
	s, ok := be.(messageSearcher)
	if !ok || m.openJID == "" || strings.TrimSpace(query) == "" {
		return nil
	}
	m.searchBusy = true
	jid := m.openJID
	return func() tea.Msg {
		hits, err := s.SearchMessages(jid, query, searchLimit)
		return searchDoneMsg{jid: jid, query: query, hits: hits, err: err}
	}
}

func (m model) handleSearchDone(msg searchDoneMsg) (tea.Model, tea.Cmd) {
	if msg.jid != m.openJID || msg.query != m.msgQuery {
		return m, nil // stale: chat or query changed meanwhile
	}
	m.searchBusy = false
	if msg.err != nil {
		m.notice = "search failed: " + logErr(msg.err)
		return m, nil
	}
	hits := make([]Message, 0, len(msg.hits))
	for _, h := range msg.hits {
		if strings.TrimSpace(h.ReactionToID) == "" {
			hits = append(hits, h)
		}
	}
	sort.SliceStable(hits, func(i, j int) bool { return msgTime(hits[i]).Before(msgTime(hits[j])) })
	if len(hits) == 0 {
		m.searchHits = nil
		if len(m.messageMatches()) == 0 {
			m.msgQuery = ""
			m.notice = "no matches in this chat"
		}
		return m, nil
	}
	m.searchHits = hits
	// Start at the hit the live filter already landed on, else the newest
	// hit at or before the cursor (searching upward, like WhatsApp), else
	// the newest hit overall.
	start := len(hits) - 1
	var selID string
	var selT time.Time
	if m.selectedMsg >= 0 && m.selectedMsg < len(m.openMsgs) {
		selID = m.openMsgs[m.selectedMsg].MsgID
		selT = msgTime(m.openMsgs[m.selectedMsg])
	}
	found := false
	for i, h := range hits {
		if h.MsgID == selID {
			start, found = i, true
			break
		}
	}
	if !found && !selT.IsZero() {
		for i := len(hits) - 1; i >= 0; i-- {
			if !msgTime(hits[i]).After(selT) {
				start = i
				break
			}
		}
	}
	return m, m.jumpToHit(start)
}

// jumpToHit selects search hit i, loading older messages first if it's
// outside the loaded window.
func (m *model) jumpToHit(i int) tea.Cmd {
	if i < 0 || i >= len(m.searchHits) {
		return nil
	}
	m.searchHitIdx = i
	id := m.searchHits[i].MsgID
	if idx := m.msgIndex(id); idx >= 0 {
		m.selectedMsg = idx
		m.rebuildContent()
		m.scrollToSelection()
		return m.loadSelectedImage()
	}
	m.loadingOlder = true
	m.pendingJump = id
	return loadMessagesUntil(m.openJID, m.mentionNames, min(m.msgWindow*2, maxMsgWindow), id)
}

// stepHit moves to the next older (dir -1) or newer (dir 1) search hit.
func (m *model) stepHit(dir int) tea.Cmd {
	next := m.searchHitIdx + dir
	if next < 0 {
		m.notice = "no older matches"
		return nil
	}
	if next >= len(m.searchHits) {
		m.notice = "no newer matches"
		return nil
	}
	return m.jumpToHit(next)
}

func msgTime(msg Message) time.Time {
	t, _ := time.Parse(time.RFC3339, msg.Timestamp)
	return t
}
