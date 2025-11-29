package buffer

import "bytes"

type Buffer struct {
	BufferId   int
	BufferName string
	FilePath   string
	Content    []byte
	Lines      *Line
	Dirty      bool
}

// InitLinesFromContent populates the linked list of Line nodes from the
// current Content field. It can be called whenever Content changes.
func (b *Buffer) InitLinesFromContent() {
	if b == nil {
		return
	}

	var head *Line
	var prev *Line

	start := 0
	for i, ch := range b.Content {
		if ch == '\n' {
			line := &Line{Data: append([]byte(nil), b.Content[start:i]...)}
			if head == nil {
				head = line
			}
			if prev != nil {
				prev.next = line
				line.prev = prev
			}
			prev = line
			start = i + 1
		}
	}

	// Handle the final line (which may be empty).
	if start <= len(b.Content) {
		line := &Line{Data: append([]byte(nil), b.Content[start:]...)}
		if head == nil {
			head = line
		}
		if prev != nil {
			prev.next = line
			line.prev = prev
		}
	}

	b.Lines = head
}

// LineAt returns the line at the given zero-based index, or nil if out of range.
func (b *Buffer) LineAt(index int) *Line {
	if b == nil || index < 0 {
		return nil
	}

	line := b.Lines
	for i := 0; line != nil && i < index; i++ {
		line = line.Next()
	}
	return line
}

// LineCount returns the number of lines in the buffer.
func (b *Buffer) LineCount() int {
	if b == nil {
		return 0
	}
	count := 0
	for line := b.Lines; line != nil; line = line.Next() {
		count++
	}
	return count
}

// InsertRuneAt inserts the rune r at the specified line and column (both
// zero-based). It updates the line list in-place and returns the resulting
// cursor position as (lineIndex, colIndex).
func (b *Buffer) InsertRuneAt(lineIdx, colIdx int, r rune) (int, int) {
	if b == nil {
		return 0, 0
	}

	// Ensure there is at least one line.
	if b.Lines == nil {
		b.Lines = &Line{}
	}

	// Find target line.
	line := b.LineAt(lineIdx)
	if line == nil {
		// Append new empty lines until we reach lineIdx.
		line = b.Lines
		for line.next != nil {
			line = line.next
		}
		for b.LineCount()-1 < lineIdx {
			newLine := &Line{prev: line}
			line.next = newLine
			line = newLine
		}
	}

	textRunes := []rune(string(line.Data))
	if colIdx < 0 {
		colIdx = 0
	}
	if colIdx > len(textRunes) {
		colIdx = len(textRunes)
	}

	if r == '\n' {
		// Split the line at colIdx.
		left := textRunes[:colIdx]
		right := textRunes[colIdx:]

		line.Data = []byte(string(left))

		newLine := &Line{
			Data: []byte(string(right)),
			next: line.next,
			prev: line,
		}
		if line.next != nil {
			line.next.prev = newLine
		}
		line.next = newLine

		return lineIdx + 1, 0
	}

	// Insert regular character into this line.
	textRunes = append(textRunes[:colIdx], append([]rune{r}, textRunes[colIdx:]...)...)
	line.Data = []byte(string(textRunes))

	return lineIdx, colIdx + 1
}

// DeleteRuneBefore deletes the rune immediately before the given (lineIdx,
// colIdx) position, returning the new cursor position. If there is nothing to
// delete, it returns the original position.
func (b *Buffer) DeleteRuneBefore(lineIdx, colIdx int) (int, int) {
	if b == nil || b.Lines == nil {
		return 0, 0
	}
	if lineIdx < 0 || colIdx < 0 {
		return 0, 0
	}

	// Find current line and its previous line.
	var prev *Line
	cur := b.Lines
	for i := 0; cur != nil && i < lineIdx; i++ {
		prev = cur
		cur = cur.next
	}
	if cur == nil {
		return lineIdx, colIdx
	}

	textRunes := []rune(string(cur.Data))

	if colIdx > 0 {
		// Delete within the current line.
		if colIdx > len(textRunes) {
			colIdx = len(textRunes)
		}
		if colIdx == 0 {
			return lineIdx, colIdx
		}
		textRunes = append(textRunes[:colIdx-1], textRunes[colIdx:]...)
		cur.Data = []byte(string(textRunes))
		return lineIdx, colIdx - 1
	}

	// colIdx == 0: delete the newline between prev and cur by merging.
	if prev == nil {
		// At the very start of the buffer, nothing to delete.
		return lineIdx, colIdx
	}

	prevRunes := []rune(string(prev.Data))
	curRunes := []rune(string(cur.Data))
	merged := append(prevRunes, curRunes...)
	prev.Data = []byte(string(merged))

	// Remove cur from the list.
	prev.next = cur.next
	if cur.next != nil {
		cur.next.prev = prev
	}

	newLineIdx := lineIdx - 1
	newColIdx := len(prevRunes)
	return newLineIdx, newColIdx
}

// RebuildContentFromLines regenerates the Content field from the linked list
// of lines, preserving line boundaries using '\n'.
func (b *Buffer) RebuildContentFromLines() {
	if b == nil {
		return
	}

	var buf bytes.Buffer
	for line := b.Lines; line != nil; line = line.Next() {
		buf.Write(line.Data)
		if line.Next() != nil {
			buf.WriteByte('\n')
		}
	}
	b.Content = buf.Bytes()
}
