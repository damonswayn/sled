package editor

import (
	"errors"
	"fmt"
	"sled/buffer"
	appio "sled/io"
	"sled/term"

	"github.com/gdamore/tcell/v2"
)

const InitialBufferId = 1

type Editor struct {
	LastBufferId  int
	Buffers       *buffer.BufferList
	CurrentBuffer *buffer.Buffer
	Terminal      *term.TerminalScreen
	TopLine       int // index of the first visual line currently displayed
}

func (e *Editor) GetCurrentBuffer() *buffer.Buffer {
	return e.CurrentBuffer
}

func (e *Editor) CreateAndSwapToBufferFromFile(filePath string, content []byte) (*buffer.Buffer, error) {
	b := &buffer.Buffer{
		BufferId:   e.LastBufferId + 1,
		BufferName: filePath,
		FilePath:   filePath,
		Content:    content,
	}
	b.InitLinesFromContent()

	e.LastBufferId++
	e.Buffers.AddBuffer(b)
	e.CurrentBuffer = b

	return b, nil
}

func (e *Editor) SwapBufferByName(bufferName string) (*buffer.Buffer, error) {
	buff := e.Buffers.GetBufferByName(bufferName)

	if buff != nil {
		e.CurrentBuffer = buff
	} else {
		return nil, errors.New("buffer not found")
	}

	return buff, nil
}

func CreateNewEditorFromOpenedFile(term *term.TerminalScreen, filePath string, content []byte) *Editor {
	buffList := &buffer.BufferList{}
	buff := &buffer.Buffer{
		BufferId:   InitialBufferId,
		BufferName: filePath,
		FilePath:   filePath,
		Content:    content,
	}
	buff.InitLinesFromContent()
	buffList.AddBuffer(buff)

	return &Editor{
		LastBufferId:  InitialBufferId,
		Buffers:       buffList,
		CurrentBuffer: buff,
		Terminal:      term,
	}
}

// Run starts the main editor loop: it renders the current buffer and reacts to
// key events until the user quits.
func (e *Editor) Run() error {
	if e == nil || e.Terminal == nil || e.Terminal.Screen == nil {
		return fmt.Errorf("editor has no terminal attached")
	}

	screen := e.Terminal.Screen
	defStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)

	for {
		// Draw the current buffer.
		screen.Clear()
		e.drawCurrentBuffer(defStyle)
		screen.ShowCursor(e.Terminal.CursorX, e.Terminal.CursorY)
		screen.Show()

		ev := screen.PollEvent()
		switch ev := ev.(type) {
		case *tcell.EventKey:
			switch ev.Key() {
			case tcell.KeyCtrlC, tcell.KeyCtrlQ, tcell.KeyEscape:
				// Quit editor.
				return nil
			case tcell.KeyCtrlS:
				if err := e.SaveCurrentBuffer(); err != nil {
					// For now, just log to stderr; later we can surface this in a status bar.
					fmt.Printf("failed to save: %v\n", err)
				}
			case tcell.KeyUp:
				e.moveCursorVertical(-1)
			case tcell.KeyDown:
				e.moveCursorVertical(1)
			case tcell.KeyLeft:
				if e.Terminal.CursorX > 0 {
					e.Terminal.CursorX--
				}
			case tcell.KeyRight:
				if e.Terminal.CursorX < e.Terminal.Width-1 {
					e.Terminal.CursorX++
				}
			case tcell.KeyBackspace, tcell.KeyBackspace2:
				e.backspaceAtCursor()
			case tcell.KeyEnter:
				e.insertRuneAtCursor('\n')
			case tcell.KeyRune:
				r := ev.Rune()
				if r != 0 {
					e.insertRuneAtCursor(r)
				}
			default:
				panic("unhandled default case")
			}
		case *tcell.EventResize:
			w, h := ev.Size()
			e.Terminal.Resize(w, h)
		}
	}
}

// drawCurrentBuffer renders the current buffer's content to the screen,
// clipping to the visible terminal area. Lines longer than the terminal width
// are soft-wrapped onto subsequent rows.
func (e *Editor) drawCurrentBuffer(style tcell.Style) {
	if e.CurrentBuffer == nil || e.Terminal == nil || e.Terminal.Screen == nil {
		return
	}

	screen := e.Terminal.Screen

	visualY := 0
	top := e.TopLine
	bottom := e.TopLine + e.Terminal.Height

	for line := e.CurrentBuffer.Lines; line != nil; line = line.Next() {
		text := string(line.Data)
		x := 0
		for _, ch := range text {
			if x >= e.Terminal.Width {
				// Wrap to the next visual line.
				x = 0
				visualY++
				if visualY >= bottom {
					return
				}
			}

			if visualY >= top && visualY < bottom {
				drawY := visualY - top
				if drawY >= 0 && drawY < e.Terminal.Height {
					screen.SetContent(x, drawY, ch, nil, style)
				}
			}

			x++
		}

		// Move to the next visual line after finishing this logical line.
		visualY++
		if visualY >= bottom {
			return
		}
	}
}

// SaveCurrentBuffer writes the current buffer's content back to its file path.
func (e *Editor) SaveCurrentBuffer() error {
	if e.CurrentBuffer == nil {
		return fmt.Errorf("no current buffer to save")
	}

	// Ensure Content matches the latest Lines.
	e.CurrentBuffer.RebuildContentFromLines()

	if e.CurrentBuffer.FilePath == "" {
		return fmt.Errorf("buffer has no file path")
	}

	return appio.SaveFileContent(e.CurrentBuffer.FilePath, e.CurrentBuffer.Content)
}

// insertRuneAtCursor inserts a rune at the current cursor position, updating
// the buffer and cursor/scroll state accordingly.
func (e *Editor) insertRuneAtCursor(r rune) {
	if e.CurrentBuffer == nil || e.Terminal == nil {
		return
	}

	lineIdx := e.TopLine + e.Terminal.CursorY
	colIdx := e.Terminal.CursorX

	newLineIdx, newColIdx := e.CurrentBuffer.InsertRuneAt(lineIdx, colIdx, r)
	e.CurrentBuffer.RebuildContentFromLines()

	e.repositionCursor(newLineIdx, newColIdx)
}

// backspaceAtCursor deletes the rune immediately before the current cursor
// position and updates cursor/scroll state.
func (e *Editor) backspaceAtCursor() {
	if e.CurrentBuffer == nil || e.Terminal == nil {
		return
	}

	lineIdx := e.TopLine + e.Terminal.CursorY
	colIdx := e.Terminal.CursorX

	newLineIdx, newColIdx := e.CurrentBuffer.DeleteRuneBefore(lineIdx, colIdx)
	e.CurrentBuffer.RebuildContentFromLines()

	e.repositionCursor(newLineIdx, newColIdx)
}

// repositionCursor moves the terminal cursor and scroll offset so that the
// given logical (lineIdx, colIdx) is visible.
func (e *Editor) repositionCursor(lineIdx, colIdx int) {
	if e.Terminal == nil {
		return
	}

	// Clamp column to the length of the target line (so we don't end up past
	// end-of-line when moving vertically).
	if e.CurrentBuffer != nil {
		line := e.CurrentBuffer.LineAt(lineIdx)
		if line == nil {
			colIdx = 0
		} else {
			runes := []rune(string(line.Data))
			if colIdx > len(runes) {
				colIdx = len(runes)
			}
		}
	}

	// Adjust vertical scroll to keep the logical line visible.
	if lineIdx < e.TopLine {
		e.TopLine = lineIdx
	} else if lineIdx >= e.TopLine+e.Terminal.Height {
		e.TopLine = lineIdx - e.Terminal.Height + 1
	}
	if e.TopLine < 0 {
		e.TopLine = 0
	}

	// Position cursor relative to the top visible line.
	relativeY := lineIdx - e.TopLine
	if relativeY < 0 {
		relativeY = 0
	}
	if relativeY >= e.Terminal.Height {
		relativeY = e.Terminal.Height - 1
	}

	e.Terminal.CursorY = relativeY

	// Horizontal position is clamped to the screen width.
	if colIdx < 0 {
		colIdx = 0
	}
	if colIdx >= e.Terminal.Width {
		colIdx = e.Terminal.Width - 1
	}
	e.Terminal.CursorX = colIdx
}

// moveCursorVertical moves the cursor up or down by one logical line while
// keeping the same column where possible. If the target line is shorter than
// the current column, the cursor is placed at the end of that line.
func (e *Editor) moveCursorVertical(delta int) {
	if e.CurrentBuffer == nil || e.Terminal == nil {
		return
	}

	currentLineIdx := e.TopLine + e.Terminal.CursorY
	targetLineIdx := currentLineIdx + delta
	if targetLineIdx < 0 || targetLineIdx >= e.CurrentBuffer.LineCount() {
		return
	}

	desiredCol := e.Terminal.CursorX
	e.repositionCursor(targetLineIdx, desiredCol)
}
