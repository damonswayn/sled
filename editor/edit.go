package editor

import (
	"fmt"

	appio "sled/io"
)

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
	contentHeight := e.contentHeight()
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

	// Horizontal position is clamped to the screen width (text area).
	if colIdx < 0 {
		colIdx = 0
	}
	maxCol := e.textAreaWidth() - 1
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
