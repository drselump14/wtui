package main

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func withDefaultKeys(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir()) // ignore the user's keys.toml
	old := appKeys
	appKeys = loadKeymap()
	t.Cleanup(func() { appKeys = old })
}

func press(m model, keys ...string) model {
	for _, k := range keys {
		var msg tea.KeyPressMsg
		switch k {
		case "esc":
			msg = tea.KeyPressMsg{Code: tea.KeyEscape}
		default:
			r := []rune(k)[0]
			msg = tea.KeyPressMsg{Code: r, Text: k}
		}
		out, _ := m.Update(msg)
		m = out.(model)
	}
	return m
}

func TestComposeNormalMode(t *testing.T) {
	withDefaultKeys(t)
	m := initialModel()
	m.openJID = "a"
	m.composing = true
	m.input.Focus()
	m.input.SetValue("hello world")

	m = press(m, "esc")
	if !m.composing || !m.composeNormal || m.input.Value() != "hello world" {
		t.Fatalf("esc should enter normal mode keeping draft: composing=%v normal=%v %q", m.composing, m.composeNormal, m.input.Value())
	}
	m = press(m, "0", "x", "z")
	if m.input.Value() != "ello world" {
		t.Fatalf("0 x should delete first char, z ignored: %q", m.input.Value())
	}
	m = press(m, "$", "a", "!")
	if m.composeNormal || m.input.Value() != "ello world!" {
		t.Fatalf("$ a ! should append: normal=%v %q", m.composeNormal, m.input.Value())
	}
	m = press(m, "esc", "0", "i", "H")
	if m.input.Value() != "Hello world!" {
		t.Fatalf("0 i H should prepend: %q", m.input.Value())
	}
	m = press(m, "esc", "esc")
	if m.composing || m.composeNormal {
		t.Fatalf("second esc should stop composing")
	}
}

func TestComposeEscOnEmptyDraftExits(t *testing.T) {
	withDefaultKeys(t)
	m := initialModel()
	m.openJID = "a"
	m.composing = true
	m.input.Focus()
	m = press(m, "esc")
	if m.composing || m.composeNormal {
		t.Fatalf("esc on empty draft should stop composing")
	}
}
