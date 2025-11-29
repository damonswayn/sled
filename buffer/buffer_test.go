package buffer

import "testing"

func TestInitLinesFromContent_SingleLine(t *testing.T) {
	b := &Buffer{
		Content: []byte("hello"),
	}

	b.InitLinesFromContent()

	if b.Lines == nil {
		t.Fatalf("expected at least one line")
	}

	if string(b.Lines.Data) != "hello" {
		t.Fatalf("expected first line to be %q, got %q", "hello", string(b.Lines.Data))
	}

	if b.Lines.Next() != nil {
		t.Fatalf("expected only one line")
	}
}

func TestInitLinesFromContent_MultipleLinesWithTrailingNewline(t *testing.T) {
	content := []byte("hello\nworld\n")
	b := &Buffer{
		Content: content,
	}

	b.InitLinesFromContent()

	// Expect: "hello", "world", "" (empty final line due to trailing newline).
	line1 := b.Lines
	if line1 == nil {
		t.Fatalf("expected first line to be non-nil")
	}
	if got := string(line1.Data); got != "hello" {
		t.Fatalf("expected first line %q, got %q", "hello", got)
	}

	line2 := line1.Next()
	if line2 == nil {
		t.Fatalf("expected second line to be non-nil")
	}
	if got := string(line2.Data); got != "world" {
		t.Fatalf("expected second line %q, got %q", "world", got)
	}
	if line2.Prev() != line1 {
		t.Fatalf("expected second line's Prev to point to first line")
	}

	line3 := line2.Next()
	if line3 == nil {
		t.Fatalf("expected third (empty) line to be non-nil")
	}
	if got := string(line3.Data); got != "" {
		t.Fatalf("expected third line to be empty string, got %q", got)
	}
	if line3.Prev() != line2 {
		t.Fatalf("expected third line's Prev to point to second line")
	}

	if line3.Next() != nil {
		t.Fatalf("expected third line to be the last line")
	}
}

func TestInsertRuneAtAndRebuildContent(t *testing.T) {
	b := &Buffer{
		Content: []byte("Hello"),
	}
	b.InitLinesFromContent()

	newLine, newCol := b.InsertRuneAt(0, 5, '!')
	if newLine != 0 || newCol != 6 {
		t.Fatalf("expected cursor at (0,6), got (%d,%d)", newLine, newCol)
	}

	b.RebuildContentFromLines()
	if string(b.Content) != "Hello!" {
		t.Fatalf("expected content to be %q, got %q", "Hello!", string(b.Content))
	}
}

func TestInsertNewlineSplitsLine(t *testing.T) {
	b := &Buffer{
		Content: []byte("HelloWorld"),
	}
	b.InitLinesFromContent()

	newLine, newCol := b.InsertRuneAt(0, 5, '\n')
	if newLine != 1 || newCol != 0 {
		t.Fatalf("expected cursor at (1,0) after newline insert, got (%d,%d)", newLine, newCol)
	}

	if b.LineCount() != 2 {
		t.Fatalf("expected 2 lines after newline insert, got %d", b.LineCount())
	}

	b.RebuildContentFromLines()
	if string(b.Content) != "Hello\nWorld" {
		t.Fatalf("expected content to be %q, got %q", "Hello\nWorld", string(b.Content))
	}
}

func TestDeleteRuneBeforeWithinLine(t *testing.T) {
	b := &Buffer{
		Content: []byte("ABC"),
	}
	b.InitLinesFromContent()

	newLine, newCol := b.DeleteRuneBefore(0, 2) // delete 'B'
	if newLine != 0 || newCol != 1 {
		t.Fatalf("expected cursor at (0,1) after delete, got (%d,%d)", newLine, newCol)
	}

	b.RebuildContentFromLines()
	if string(b.Content) != "AC" {
		t.Fatalf("expected content to be %q, got %q", "AC", string(b.Content))
	}
}

func TestDeleteRuneBeforeMergesLines(t *testing.T) {
	b := &Buffer{
		Content: []byte("Hello\nWorld"),
	}
	b.InitLinesFromContent()

	newLine, newCol := b.DeleteRuneBefore(1, 0) // merge lines at start of second line
	if newLine != 0 {
		t.Fatalf("expected new line index 0 after merge, got %d", newLine)
	}

	b.RebuildContentFromLines()
	if string(b.Content) != "HelloWorld" {
		t.Fatalf("expected content to be %q, got %q", "HelloWorld", string(b.Content))
	}

	if newCol != len("Hello") {
		t.Fatalf("expected cursor column %d after merge, got %d", len("Hello"), newCol)
	}
}
