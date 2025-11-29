package editor

import (
	"sled/term"
	"testing"

	"github.com/gdamore/tcell/v2"
)

func TestModelineShowsFilenameDirtyAndPosition(t *testing.T) {
	sim := tcell.NewSimulationScreen("")
	if err := sim.Init(); err != nil {
		t.Fatalf("failed to init simulation screen: %v", err)
	}
	defer sim.Fini()

	termScreen := &term.TerminalScreen{
		Screen:  sim,
		Width:   40,
		Height:  4,
		CursorX: 0,
		CursorY: 0,
	}

	content := []byte("abc\ndef")
	e := CreateNewEditorFromOpenedFile(termScreen, "/path/to/file.sl", content)

	// Mark as dirty and move cursor to line 2, column 3 (1-based display).
	e.CurrentBuffer.Dirty = true
	e.repositionCursor(1, 2)

	baseStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)
	e.drawCurrentBuffer(baseStyle)
	e.drawModeline(baseStyle)

	y := termScreen.Height - 1

	// Read back the modeline row as a string.
	var runes []rune
	for x := 0; x < termScreen.Width; x++ {
		ch, _, _ := sim.Get(x, y)
		runes = append(runes, []rune(ch)...)
	}
	line := string(runes)

	if line == "" {
		t.Fatalf("expected modeline to contain text, got empty line")
	}

	if !containsSubstring(line, "file.sl") {
		t.Fatalf("expected modeline to contain file name %q, got %q", "file.sl", line)
	}

	if !containsSubstring(line, "[1]") {
		t.Fatalf("expected modeline to contain buffer id %q, got %q", "[1]", line)
	}

	if !containsSubstring(line, "*") {
		t.Fatalf("expected modeline to indicate dirty buffer with '*', got %q", line)
	}

	if !containsSubstring(line, "Ln 2, Col 3") {
		t.Fatalf("expected modeline to contain position %q, got %q", "Ln 2, Col 3", line)
	}
}

func containsSubstring(s, sub string) bool {
	return len(sub) == 0 || (len(s) >= len(sub) && (s == sub || len(s) > len(sub) && (containsSubstring(s[1:], sub) || s[:len(sub)] == sub)))
}
