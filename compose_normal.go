package main

import (
	tea "charm.land/bubbletea/v2"
)

// taKey builds a synthetic key press to drive the compose textarea through
// its own default keymap (character/word/line motions, deletes), so normal
// mode doesn't reimplement the textarea's cursor bookkeeping.
func taKey(code rune, mod tea.KeyMod) tea.KeyPressMsg {
	return tea.KeyPressMsg{Code: code, Mod: mod}
}

var (
	taLeft      = taKey(tea.KeyLeft, 0)
	taRight     = taKey(tea.KeyRight, 0)
	taUp        = taKey(tea.KeyUp, 0)
	taDown      = taKey(tea.KeyDown, 0)
	taWordLeft  = taKey(tea.KeyLeft, tea.ModAlt)
	taWordRight = taKey(tea.KeyRight, tea.ModAlt)
	taHome      = taKey(tea.KeyHome, 0)
	taEnd       = taKey(tea.KeyEnd, 0)
	taDelete    = taKey(tea.KeyDelete, 0)
	taKillEOL   = taKey('k', tea.ModCtrl)
)

// composeNormalKey handles key in the send box's vim-style normal mode
// (see model.composeNormal). It reports whether the key was consumed; keys
// it leaves alone (esc, enter, ctrl+n, alt+a, …) fall through to the
// regular compose keymap, except plain printable keys, which normal mode
// swallows so they never end up typed into the draft.
func (m *model) composeNormalKey(key string) (bool, tea.Cmd) {
	var seq []tea.KeyPressMsg
	insert := false
	switch key {
	case "h", "left", "backspace":
		seq = []tea.KeyPressMsg{taLeft}
	case "l", "right", "space":
		seq = []tea.KeyPressMsg{taRight}
	case "j", "down":
		seq = []tea.KeyPressMsg{taDown}
	case "k", "up":
		seq = []tea.KeyPressMsg{taUp}
	case "w", "e":
		seq = []tea.KeyPressMsg{taWordRight}
	case "b":
		seq = []tea.KeyPressMsg{taWordLeft}
	case "0", "^", "home":
		seq = []tea.KeyPressMsg{taHome}
	case "$", "end":
		seq = []tea.KeyPressMsg{taEnd}
	case "g":
		m.input.MoveToBegin()
		return true, nil
	case "G":
		m.input.MoveToEnd()
		return true, nil
	case "x", "delete":
		seq = []tea.KeyPressMsg{taDelete}
	case "D":
		seq = []tea.KeyPressMsg{taKillEOL}
	case "C":
		seq, insert = []tea.KeyPressMsg{taKillEOL}, true
	case "i":
		insert = true
	case "a":
		seq, insert = []tea.KeyPressMsg{taRight}, true
	case "I":
		seq, insert = []tea.KeyPressMsg{taHome}, true
	case "A":
		seq, insert = []tea.KeyPressMsg{taEnd}, true
	case "o":
		m.input.CursorEnd()
		m.input.InsertRune('\n')
		m.composeNormal = false
		return true, nil
	default:
		if len([]rune(key)) == 1 {
			return true, nil // unbound printable key: ignore, never type it
		}
		return false, nil
	}
	var cmds []tea.Cmd
	for _, k := range seq {
		var cmd tea.Cmd
		m.input, cmd = m.input.Update(k)
		cmds = append(cmds, cmd)
	}
	if insert {
		m.composeNormal = false
	}
	return true, tea.Batch(cmds...)
}
