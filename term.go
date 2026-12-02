package main

// termResyncSeq re-enables the terminal modes Bubble Tea sets up once at
// startup and otherwise only re-sends when they change.
//
// Under dtach (the tui launcher runs wtui as `dtach -A … -r winch`) the
// terminal that is attached isn't the one that saw startup: dtach creates
// the session and starts wtui before its client connects, and every
// reattach is a fresh kitty window. dtach forwards output but keeps no
// terminal state, so that window never got the hide-cursor sequence (the
// real cursor shows and jumps around as each frame is drawn), alt screen,
// bracketed paste, or the keyboard enhancements that tell shift+enter
// from enter. dtach's winch redraw only gets Bubble Tea to repaint cells.
//
// Sent on every WindowSizeMsg. Each sequence is a no-op on a terminal
// already in that state; kitty keyboard flags are set (CSI = 1 ; 1 u) on
// the current stack entry instead of pushed, so repeated resizes don't
// grow the stack that Bubble Tea pops once on exit.
const termResyncSeq = "\x1b[?1049h" + // alt screen; ClearScreen follows, so a redraw is forced either way
	"\x1b[?25l" + // hide cursor; the compose box draws its own
	"\x1b[?2004h" + // bracketed paste
	"\x1b[>4;2m" + // xterm modifyOtherKeys level 2
	"\x1b[=1;1u" // kitty keyboard: disambiguate escape codes
