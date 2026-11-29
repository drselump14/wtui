package main

import (
	"slices"
	"testing"
)

func TestPollTally(t *testing.T) {
	p := &Poll{
		Options:    []string{"a", "b", "c"},
		Aggregates: map[string]int{"a": 2, "b": 0, "c": 1},
		Voters: []PollVoter{
			{JID: "111@s.whatsapp.net", Selected: []string{"a", "c"}},
			{JID: "222@lid", Selected: []string{"a"}},
			{JID: "333@lid", Selected: nil},
		},
	}
	counts, mine, voters := pollTally(p, map[string]bool{"222": true})
	if !slices.Equal(counts, []int{2, 0, 1}) || !slices.Equal(mine, []bool{true, false, false}) || voters != 2 {
		t.Fatalf("got %v %v %d", counts, mine, voters)
	}
	p.Aggregates = nil
	counts, _, _ = pollTally(p, nil)
	if !slices.Equal(counts, []int{2, 0, 1}) {
		t.Fatalf("fallback counts %v", counts)
	}
}

func TestAttachPollsDropsVoteRows(t *testing.T) {
	old := be
	be = fakePollBackend{}
	defer func() { be = old }()
	msgs := attachPolls("c", []Message{
		{MsgID: "p", Text: "Poll: lunch?"},
		{MsgID: "v", Text: pollVoteText},
		{MsgID: "t", Text: "hi"},
	})
	if len(msgs) != 2 || msgs[0].Poll == nil || msgs[0].Poll.Question != "lunch?" || msgs[1].Poll != nil {
		t.Fatalf("got %+v", msgs)
	}
}

type fakePollBackend struct{ wacliBackend }

func (fakePollBackend) FetchPoll(chatID, msgID string) (*Poll, error) {
	return &Poll{Question: "lunch?", Options: []string{"yes", "no"}}, nil
}
