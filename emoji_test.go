package main

import "testing"

func TestActiveEmojiQuery(t *testing.T) {
	cases := []struct {
		in    string
		query string
		ok    bool
	}{
		{":th", "th", true},
		{"nice :thumbs", "thumbs", true},
		{"line\n:+1", "+1", true},
		{":t", "", false},    // too short
		{":)", "", false},    // smiley, not a shortcode
		{"10:30", "", false}, // colon mid-word
		{"https://x", "", false},
		{":thumbs up", "", false},
		{"no colon", "", false},
	}
	for _, c := range cases {
		q, ok := activeEmojiQuery(c.in)
		if q != c.query || ok != c.ok {
			t.Errorf("activeEmojiQuery(%q) = %q, %v; want %q, %v", c.in, q, ok, c.query, c.ok)
		}
	}
}

func TestExpandTrailingShortcode(t *testing.T) {
	cases := []struct {
		in, out string
		ok      bool
	}{
		{":thumbsup:", "👍", true},
		{"great :+1:", "great 👍", true},
		{":fire:", "🔥", true},
		{":nope_not_real:", ":nope_not_real:", false},
		{"at 10:30:", "at 10:30:", false},
		{"plain", "plain", false},
	}
	for _, c := range cases {
		out, ok := expandTrailingShortcode(c.in)
		if out != c.out || ok != c.ok {
			t.Errorf("expandTrailingShortcode(%q) = %q, %v; want %q, %v", c.in, out, ok, c.out, c.ok)
		}
	}
}

func TestEmojiCandidatesPrefixFirst(t *testing.T) {
	cands := emojiCandidatesFor("thumbs")
	if len(cands) < 2 || cands[0].code != "thumbsup" || cands[1].code != "thumbsdown" {
		t.Fatalf("emojiCandidatesFor(thumbs) = %v", cands)
	}
	if got := emojiCandidatesFor("heart"); len(got) != 8 || got[0].code != "heart" {
		t.Fatalf("emojiCandidatesFor(heart) = %v", got)
	}
}

func TestEmojiCandidatesFuzzy(t *testing.T) {
	cases := map[string]string{
		"thmup":   "👍",  // subsequence
		"thubsup": "👍",  // transposition typo
		"fier":    "🔥",  // typo
		"cofee":   "☕",  // missing letter
		"hart":    "❤️", // typo beats "chart"
		"haha":    "😂",  // keyword
		"party":   "🥳",
		"idk":     "🤷",
		"sad":     "😢",
		"smiel":   "😄",
	}
	for q, want := range cases {
		got := emojiCandidatesFor(q)
		if len(got) == 0 || got[0].emoji != want {
			t.Errorf("emojiCandidatesFor(%q)[0] = %v; want %s", q, got, want)
		}
	}
}

func TestEmojiCandidatesNoNoise(t *testing.T) {
	// Aliases collapse to one entry, and fuzzy junk is dropped once a
	// name match exists.
	if got := emojiCandidatesFor("thu"); len(got) != 2 {
		t.Errorf("emojiCandidatesFor(thu) = %v; want only thumbsup/thumbsdown", got)
	}
	if got := emojiCandidatesFor("thmup"); len(got) != 1 {
		t.Errorf("emojiCandidatesFor(thmup) = %v; want only thumbsup", got)
	}
}
