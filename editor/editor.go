package editor

import (
	"errors"
	"fmt"
	"path/filepath"
	"sled/buffer"
	appio "sled/io"
	"sled/term"
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
)

const InitialBufferId = 1

// Simple slang syntax highlighting configuration.
var slangKeywords = map[string]struct{}{
	"let": {}, "for": {}, "while": {}, "if": {}, "else": {}, "return": {}, "fn": {}, "function": {},
}

// Width (in terminal cells) reserved for the line-number sidebar (gutter).
const lineNumberGutterWidth = 4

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
		// Draw the current buffer and modeline.
		screen.Clear()
		e.drawCurrentBuffer(defStyle)
		e.drawModeline(defStyle)
		// Cursor is positioned in the text area to the right of the gutter.
		screen.ShowCursor(lineNumberGutterWidth+e.Terminal.CursorX, e.Terminal.CursorY)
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

	contentHeight := e.Terminal.Height - 1 // reserve last row for modeline
	if contentHeight <= 0 {
		return
	}

	visualY := 0
	top := e.TopLine
	bottom := e.TopLine + contentHeight
	contentWidth := e.Terminal.Width - lineNumberGutterWidth
	if contentWidth <= 0 {
		return
	}

	lineIndex := 0

	for line := e.CurrentBuffer.Lines; line != nil; line = line.Next() {
		text := string(line.Data)

		// Prepare runes and per-rune styles (for syntax highlighting) for this
		// logical line.
		var runes []rune
		var styles []tcell.Style
		if e.shouldHighlightAsGo() {
			runes, styles = highlightGoLine(text, style)
		} else {
			runes = []rune(text)
		}

		// Draw the line number gutter for the first visual row of this logical
		// line, if it is within the visible window.
		if visualY >= top && visualY < bottom {
			drawY := visualY - top
			if drawY >= 0 && drawY < e.Terminal.Height {
				lineNumStr := fmt.Sprintf("%*d", lineNumberGutterWidth-1, lineIndex+1)
				gutterStyle := style.Foreground(tcell.ColorDarkGrey)
				for i, r := range []rune(lineNumStr) {
					if i >= lineNumberGutterWidth-1 {
						break
					}
					screen.SetContent(i, drawY, r, nil, gutterStyle)
				}
				// Separator space between gutter and text.
				screen.SetContent(lineNumberGutterWidth-1, drawY, ' ', nil, gutterStyle)
			}
		}

		x := 0
		for i, ch := range runes {
			if x >= contentWidth {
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
					rStyle := style
					if styles != nil && i < len(styles) {
						rStyle = styles[i]
					}
					screen.SetContent(lineNumberGutterWidth+x, drawY, ch, nil, rStyle)
				}
			}

			x++
		}

		// Move to the next visual line after finishing this logical line.
		visualY++
		if visualY >= bottom {
			return
		}
		lineIndex++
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

	if err := appio.SaveFileContent(e.CurrentBuffer.FilePath, e.CurrentBuffer.Content); err != nil {
		return err
	}

	e.CurrentBuffer.Dirty = false
	return nil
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
	e.CurrentBuffer.Dirty = true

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
	e.CurrentBuffer.Dirty = true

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

	// Adjust vertical scroll to keep the logical line visible within the
	// content area (excluding modeline).
	contentHeight := e.Terminal.Height - 1
	if contentHeight <= 0 {
		contentHeight = 1
	}
	if lineIdx < e.TopLine {
		e.TopLine = lineIdx
	} else if lineIdx >= e.TopLine+contentHeight {
		e.TopLine = lineIdx - contentHeight + 1
	}
	if e.TopLine < 0 {
		e.TopLine = 0
	}

	// Position cursor relative to the top visible line, within the content
	// area.
	relativeY := lineIdx - e.TopLine
	if relativeY < 0 {
		relativeY = 0
	}
	if relativeY >= contentHeight {
		relativeY = contentHeight - 1
	}

	e.Terminal.CursorY = relativeY

	// Horizontal position is clamped to the screen width.
	if colIdx < 0 {
		colIdx = 0
	}
	maxCol := e.Terminal.Width - lineNumberGutterWidth - 1
	if maxCol < 0 {
		maxCol = 0
	}
	if colIdx > maxCol {
		colIdx = maxCol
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

// drawModeline renders a single status line on the bottom row, showing basic
// information such as file name, dirty state, and cursor position.
func (e *Editor) drawModeline(base tcell.Style) {
	if e.Terminal == nil || e.Terminal.Screen == nil {
		return
	}

	screen := e.Terminal.Screen
	width := e.Terminal.Width
	height := e.Terminal.Height
	if width <= 0 || height <= 0 {
		return
	}
	y := height - 1

	// Gather status information.
	filename := "[No Name]"
	if e.CurrentBuffer != nil && e.CurrentBuffer.FilePath != "" {
		filename = filepath.Base(e.CurrentBuffer.FilePath)
	}

	dirty := "-"
	if e.CurrentBuffer != nil && e.CurrentBuffer.Dirty {
		dirty = "*"
	}

	lineIdx := e.TopLine + e.Terminal.CursorY
	colIdx := e.Terminal.CursorX
	lineText := fmt.Sprintf("Ln %d, Col %d", lineIdx+1, colIdx+1)

	text := fmt.Sprintf(" %s %s  %s ", filename, dirty, lineText)

	runes := []rune(text)
	if len(runes) < width {
		padding := make([]rune, width-len(runes))
		for i := range padding {
			padding[i] = ' '
		}
		runes = append(runes, padding...)
	} else if len(runes) > width {
		runes = runes[:width]
	}

	style := base.Foreground(tcell.ColorBlack).Background(tcell.ColorLightGrey)
	for x, r := range runes {
		screen.SetContent(x, y, r, nil, style)
	}
}

// shouldHighlightAsGo reports whether the current buffer should be highlighted
// using simple Go syntax rules.
func (e *Editor) shouldHighlightAsGo() bool {
	if e.CurrentBuffer == nil {
		return false
	}
	return strings.HasSuffix(e.CurrentBuffer.FilePath, ".sl")
}

// highlightGoLine tokenises a single line of Go source into runes and
// per-rune styles. It supports basic keywords, comments (//...), strings, and
// numbers.
func highlightGoLine(text string, base tcell.Style) ([]rune, []tcell.Style) {
	runes := []rune(text)
	if len(runes) == 0 {
		return runes, nil
	}

	styles := make([]tcell.Style, len(runes))
	for i := range styles {
		styles[i] = base
	}

	keywordStyle := base.Foreground(tcell.ColorYellow)
	commentStyle := base.Foreground(tcell.ColorGrey)
	stringStyle := base.Foreground(tcell.ColorGreen)
	numberStyle := base.Foreground(tcell.ColorLightBlue)

	i := 0
	for i < len(runes) {
		ch := runes[i]

		// Line comment: //...
		if ch == '/' && i+1 < len(runes) && runes[i+1] == '/' {
			for j := i; j < len(runes); j++ {
				styles[j] = commentStyle
			}
			break
		}

		// String literal starting with "
		if ch == '"' {
			styles[i] = stringStyle
			i++
			for i < len(runes) {
				styles[i] = stringStyle
				if runes[i] == '"' {
					i++
					break
				}
				i++
			}
			continue
		}

		// Identifier or keyword.
		if unicode.IsLetter(ch) || ch == '_' {
			start := i
			i++
			for i < len(runes) && (unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i]) || runes[i] == '_') {
				i++
			}
			word := string(runes[start:i])
			if _, ok := slangKeywords[word]; ok {
				for j := start; j < i; j++ {
					styles[j] = keywordStyle
				}
			}
			continue
		}

		// Number literal (simple decimal).
		if unicode.IsDigit(ch) {
			start := i
			i++
			for i < len(runes) && unicode.IsDigit(runes[i]) {
				i++
			}
			for j := start; j < i; j++ {
				styles[j] = numberStyle
			}
			continue
		}

		i++
	}

	return runes, styles
}
