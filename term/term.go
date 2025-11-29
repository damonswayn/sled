package term

import "github.com/gdamore/tcell/v2"

type TerminalScreen struct {
	Screen  tcell.Screen
	Width   int
	Height  int
	CursorX int
	CursorY int
}

// CreateNewTerminalScreen initialises a new tcell screen and wraps it in a
// TerminalScreen. The caller is responsible for calling Fini when done.
func CreateNewTerminalScreen() (*TerminalScreen, error) {
	s, err := tcell.NewScreen()
	if err != nil {
		return nil, err
	}

	if err := s.Init(); err != nil {
		return nil, err
	}

	width, height := s.Size()
	return &TerminalScreen{
		Screen:  s,
		Width:   width,
		Height:  height,
		CursorX: 0,
		CursorY: 0,
	}, nil
}

// Fini shuts down the underlying tcell screen.
func (t *TerminalScreen) Fini() {
	if t == nil || t.Screen == nil {
		return
	}
	t.Screen.Fini()
}

// Clear clears the screen.
func (t *TerminalScreen) Clear() {
	if t == nil || t.Screen == nil {
		return
	}
	t.Screen.Clear()
}

// Show flushes any pending updates to the screen.
func (t *TerminalScreen) Show() {
	if t == nil || t.Screen == nil {
		return
	}
	t.Screen.Show()
}

// SetCursor moves the cursor to the requested position.
func (t *TerminalScreen) SetCursor(x, y int) {
	if t == nil || t.Screen == nil {
		return
	}
	t.CursorX = x
	t.CursorY = y
	t.Screen.ShowCursor(x, y)
}

// Resize updates cached dimensions when the underlying screen is resized.
func (t *TerminalScreen) Resize(width, height int) {
	t.Width = width
	t.Height = height
}
