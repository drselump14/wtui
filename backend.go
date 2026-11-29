package main

// Backend is a chat service wtui's UI drives: WhatsApp (via the wacli CLI,
// see wacliBackend) or Apple Messages. IDs are opaque strings the backend
// hands out in Chat.JID / Message.MsgID and gets back unchanged.
type Backend interface {
	// Name is the service's user-facing name, e.g. for notices.
	Name() string
	// Caps reports which optional features the backend supports; the UI
	// shows a notice instead of calling an unsupported method.
	Caps() Caps

	FetchChats() ([]Chat, error)
	// FetchMessages returns chatID's latest limit messages, oldest first.
	FetchMessages(chatID string, limit int) ([]Message, error)
	MarkChatRead(chatID string) error
	SendText(chatID, text, replyTo string, mentions []string) error
	SendFile(chatID, path, caption, replyTo string) error
	SendSticker(chatID, path, replyTo string) error
	SendReact(chatID, msgID, senderID, emoji string) error
	DeleteMessage(chatID, msgID string, forMe bool) error
	ResolveMentionNames(ids []string) (map[string]string, error)
	FetchOwnMentionIDs() (map[string]bool, error)
	// DownloadMedia returns a local path to msgID's media, fetching it
	// first if the backend needs to.
	DownloadMedia(chatID, msgID string) (string, error)
}

// Caps lists optional backend features. Everything not listed here
// (chats, messages, sending text and files, opening media) is required.
type Caps struct {
	Reply    bool // send a message as a quoted reply to another
	React    bool // add/remove a reaction
	Delete   bool // delete a message
	MarkRead bool // mark a chat read
	Mentions bool // @mention autocomplete and tagging
	Stickers bool // send a file as a sticker
}

// be is the active backend, chosen in main() before the UI starts.
var be Backend = wacliBackend{}

// appName is "wtui" (WhatsApp) or "mtui" (Apple Messages), from the name
// the binary runs as or -backend. It names the config directory
// (~/.config/<appName>/keys.toml) and log file (~/.<appName>.log), so the
// two keep separate keybindings.
var appName = "wtui"

// unsupportedAction reports whether a browse-mode action needs a feature
// the active backend lacks, and if so a short name for that feature for
// the "not supported" notice.
func unsupportedAction(action string) (feature string, unsupported bool) {
	c := be.Caps()
	switch action {
	case "reply":
		return "Replying to a message", !c.Reply
	case "react":
		return "Reacting", !c.React
	case "delete":
		return "Deleting messages", !c.Delete
	case "markChatRead", "markMutedRead":
		return "Marking chats read", !c.MarkRead
	}
	return "", false
}

// messageSearcher is an optional Backend feature: full-history search of
// one chat, beyond the messages wtui has loaded. Backends without it fall
// back to filtering the loaded messages only.
type messageSearcher interface {
	// SearchMessages returns up to limit of chatID's messages matching
	// query, in no particular order.
	SearchMessages(chatID, query string, limit int) ([]Message, error)
}

// historyBackfiller is an optional Backend feature: asking the phone for
// messages older than anything stored locally.
type historyBackfiller interface {
	// BackfillHistory requests up to count older messages for chatID and
	// reports how many were added to the local store.
	BackfillHistory(chatID string, count int) (added int, err error)
}

// pollFetcher is an optional Backend feature: a poll's options and current
// vote tally. Backends without it show a poll as its plain "Poll: …" text.
type pollFetcher interface {
	// FetchPoll returns the poll created by message msgID in chatID.
	FetchPoll(chatID, msgID string) (*Poll, error)
}

// Poll is a poll message's options and votes, attached to its Message.
type Poll struct {
	Question   string         `json:"question"`
	Options    []string       `json:"options"`
	Selectable int            `json:"selectable_count"` // max picks; 0 = any number
	Aggregates map[string]int `json:"aggregates"`       // option → vote count
	Voters     []PollVoter    `json:"voters"`
}

// PollVoter is one participant's current picks on a poll.
type PollVoter struct {
	JID      string   `json:"jid"`
	Name     string   `json:"name"`
	Selected []string `json:"selected"`
}
