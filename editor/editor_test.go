package editor

import (
	"os"
	"path/filepath"
	"sled/io"
	"sled/term"
	"sled/test"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

const TestFileAPath = "./../test_files/file_a.txt"
const TestFileBPath = "./../test_files/file_b.txt"

func TestCreateNewEditorFromOpenedFile(t *testing.T) {
	currentTestPath := test.GetCurrentTestPath(t)
	testFileAPath, err := io.CanonicalisePath(currentTestPath + TestFileAPath)
	if err != nil {
		t.Fatalf("Failed to get absolute path: %v", err)
	}

	if !io.DoesFileExist(testFileAPath) {
		t.Fatalf("File %s does not exist", testFileAPath)
	}

	content, err := io.LoadFileContent(testFileAPath)
	if err != nil {
		t.Fatalf("Failed to load file content: %v", err)
	}

	e := CreateNewEditorFromOpenedFile(nil, testFileAPath, content)

	if e.CurrentBuffer.FilePath != testFileAPath {
		t.Fatalf("Expected current buffer file path to be %s, got %s", testFileAPath, e.CurrentBuffer.FilePath)
	}

	if string(e.CurrentBuffer.Content) != string(content) {
		t.Fatalf("Buffer content does not match loaded content")
	}

	if e.Buffers.GetBufferById(1) == nil {
		t.Fatalf("Buffer with ID 1 should exist in the buffer list")
	}

	if e.Buffers.GetBufferByName(testFileAPath) == nil {
		t.Fatalf("Buffer with name %s should not exist in the buffer list", testFileAPath)
	}
}

func TestSwappingBuffers(t *testing.T) {
	currentTestPath := test.GetCurrentTestPath(t)
	testFileAPath, err := io.CanonicalisePath(currentTestPath + TestFileAPath)
	if err != nil {
		t.Fatalf("Failed to get absolute path: %v", err)
	}

	testFileBPath, err := io.CanonicalisePath(currentTestPath + TestFileBPath)
	if err != nil {
		t.Fatalf("Failed to get absolute path: %v", err)
	}

	if !io.DoesFileExist(testFileAPath) {
		t.Fatalf("File %s does not exist", testFileAPath)
	}

	if !io.DoesFileExist(testFileBPath) {
		t.Fatalf("File %s does not exist", testFileBPath)
	}

	contentA, err := io.LoadFileContent(testFileAPath)
	if err != nil {
		t.Fatalf("Failed to load file content: %v", err)
	}

	contentB, err := io.LoadFileContent(testFileBPath)
	if err != nil {
		t.Fatalf("Failed to load file content: %v", err)
	}

	e := CreateNewEditorFromOpenedFile(nil, testFileAPath, contentA)
	_, err = e.CreateAndSwapToBufferFromFile(testFileBPath, contentB)
	if err != nil {
		t.Fatalf("Failed to create and swap to buffer: %v", err)
	}

	if e.CurrentBuffer.FilePath != testFileBPath {
		t.Fatalf("Expected current buffer file path to be %s, got %s", testFileBPath, e.CurrentBuffer.FilePath)
	}

	if string(e.CurrentBuffer.Content) != string(contentB) {
		t.Fatalf("Buffer content does not match loaded content for file B")
	}
}

func TestEditorRunRendersBufferAndHandlesQuit(t *testing.T) {
	// Use tcell's simulation screen so we can drive events in tests.
	sim := tcell.NewSimulationScreen("")
	if err := sim.Init(); err != nil {
		t.Fatalf("failed to init simulation screen: %v", err)
	}
	defer sim.Fini()

	termScreen := &term.TerminalScreen{
		Screen:  sim,
		Width:   80,
		Height:  24,
		CursorX: 0,
		CursorY: 0,
	}

	content := []byte("Hello\nWorld")
	e := CreateNewEditorFromOpenedFile(termScreen, "dummy.txt", content)

	done := make(chan error, 1)
	go func() {
		done <- e.Run()
	}()

	// Allow the first render to complete.
	time.Sleep(10 * time.Millisecond)

	// Verify that the first character of the buffer has been drawn at the
	// start of the text area (right of the gutter).
	mainRune, _, _ := sim.Get(lineNumberGutterWidth, 0)
	if mainRune != "H" {
		t.Fatalf("expected 'H' at (0,0), got %q", mainRune)
	}

	// Inject a quit key so that Run exits.
	sim.InjectKey(tcell.KeyCtrlQ, 'q', tcell.ModNone)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("editor.Run returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("editor.Run did not exit in time after quit key")
	}
}

func TestEditorRunArrowKeysMoveCursor(t *testing.T) {
	sim := tcell.NewSimulationScreen("")
	if err := sim.Init(); err != nil {
		t.Fatalf("failed to init simulation screen: %v", err)
	}
	defer sim.Fini()

	termScreen := &term.TerminalScreen{
		Screen:  sim,
		Width:   10,
		Height:  5,
		CursorX: 0,
		CursorY: 0,
	}

	content := []byte("Line1\nLine2")
	e := CreateNewEditorFromOpenedFile(termScreen, "dummy.txt", content)

	done := make(chan error, 1)
	go func() {
		done <- e.Run()
	}()

	// Give the loop time to start.
	time.Sleep(10 * time.Millisecond)

	// Move cursor down and right within bounds.
	sim.InjectKey(tcell.KeyDown, 0, tcell.ModNone)
	sim.InjectKey(tcell.KeyRight, 0, tcell.ModNone)

	// Allow events to be processed.
	time.Sleep(10 * time.Millisecond)

	if termScreen.CursorY != 1 {
		t.Fatalf("expected CursorY to be 1 after KeyDown, got %d", termScreen.CursorY)
	}
	if termScreen.CursorX != 1 {
		t.Fatalf("expected CursorX to be 1 after KeyRight, got %d", termScreen.CursorX)
	}

	// Send quit key to terminate Run.
	sim.InjectKey(tcell.KeyCtrlQ, 'q', tcell.ModNone)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("editor.Run returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("editor.Run did not exit in time after quit key")
	}
}

func TestEditorVerticalScrollingWhenContentExceedsHeight(t *testing.T) {
	sim := tcell.NewSimulationScreen("")
	if err := sim.Init(); err != nil {
		t.Fatalf("failed to init simulation screen: %v", err)
	}
	defer sim.Fini()

	termScreen := &term.TerminalScreen{
		Screen:  sim,
		Width:   8,
		Height:  3,
		CursorX: 0,
		CursorY: 0,
	}

	// Four short lines; with height 3 only three are visible at a time.
	content := []byte("L1\nL2\nL3\nL4\n")
	e := CreateNewEditorFromOpenedFile(termScreen, "dummy.txt", content)

	done := make(chan error, 1)
	go func() {
		done <- e.Run()
	}()

	// Allow initial render.
	time.Sleep(10 * time.Millisecond)

	// Initially, top row should show "L1" starting at the text area.
	ch0, _, _ := sim.Get(lineNumberGutterWidth+1, 0)
	if ch0 != "1" {
		t.Fatalf("expected '1' in first row before scrolling, got %q", ch0)
	}

	// Move cursor down to the bottom of the screen, then one more time to trigger scroll.
	sim.InjectKey(tcell.KeyDown, 0, tcell.ModNone) // CursorY: 1
	sim.InjectKey(tcell.KeyDown, 0, tcell.ModNone) // CursorY: 2
	sim.InjectKey(tcell.KeyDown, 0, tcell.ModNone) // CursorY stays 2, TopLine++

	time.Sleep(10 * time.Millisecond)

	// After scrolling, the top visible logical line should now be "L3" because
	// the cursor was moved to the bottom of the content area (line index 2).
	ch1, _, _ := sim.Get(lineNumberGutterWidth+1, 0)
	if ch1 != "3" {
		t.Fatalf("expected '3' in first row after scrolling, got %q", ch1)
	}

	// Quit the editor loop.
	sim.InjectKey(tcell.KeyCtrlQ, 'q', tcell.ModNone)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("editor.Run returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("editor.Run did not exit in time after quit key")
	}
}

func TestDrawCurrentBufferWrapsLongLines(t *testing.T) {
	sim := tcell.NewSimulationScreen("")
	if err := sim.Init(); err != nil {
		t.Fatalf("failed to init simulation screen: %v", err)
	}
	defer sim.Fini()

	termScreen := &term.TerminalScreen{
		Screen:  sim,
		Width:   9,
		Height:  3,
		CursorX: 0,
		CursorY: 0,
	}

	// One long line that should wrap across multiple visual lines.
	content := []byte("ABCDEFGHI")
	e := CreateNewEditorFromOpenedFile(termScreen, "dummy.txt", content)

	// Draw once using a default style.
	style := tcell.StyleDefault
	e.drawCurrentBuffer(style)

	// First row (in the text area) should contain "ABCDE".
	for i, r := range []rune("ABCDE") {
		ch, _, _ := sim.Get(lineNumberGutterWidth+i, 0)
		if ch != string(r) {
			t.Fatalf("expected %q at (x=%d,y=0), got %q", string(r), i, ch)
		}
	}

	// Second row (in the text area) should contain "FGHI".
	for i, r := range []rune("FGHI") {
		ch, _, _ := sim.Get(lineNumberGutterWidth+i, 1)
		if ch != string(r) {
			t.Fatalf("expected %q at (x=%d,y=1), got %q", string(r), i, ch)
		}
	}
}

func TestGoSyntaxHighlightingKeywordsAndComments(t *testing.T) {
	sim := tcell.NewSimulationScreen("")
	if err := sim.Init(); err != nil {
		t.Fatalf("failed to init simulation screen: %v", err)
	}
	defer sim.Fini()

	termScreen := &term.TerminalScreen{
		Screen:  sim,
		Width:   80,
		Height:  5,
		CursorX: 0,
		CursorY: 0,
	}

	content := []byte("let x = 5; // comment")
	e := CreateNewEditorFromOpenedFile(termScreen, "dummy.sl", content)

	// Draw with a known base style (white on black).
	baseStyle := tcell.StyleDefault.Foreground(tcell.ColorWhite).Background(tcell.ColorBlack)
	e.drawCurrentBuffer(baseStyle)

	// First rune 'l' of the keyword "let" should be drawn using a non-default
	// (keyword) color at the start of the text area.
	ch, style, _ := sim.Get(lineNumberGutterWidth, 0)
	if ch != "l" {
		t.Fatalf("expected 'p' at (0,0), got %q", ch)
	}
	fg, _, _ := style.Decompose()
	if fg != tcell.ColorYellow {
		t.Fatalf("expected keyword foreground color %v, got %v", tcell.ColorYellow, fg)
	}

	// Find the start of the comment ("//") and ensure it has comment colour.
	foundComment := false
	for x := 0; x < termScreen.Width; x++ {
		ch, style, _ := sim.Get(x, 0)
		if ch == "/" { // first slash of "//"
			fg, _, _ := style.Decompose()
			if fg != tcell.ColorGrey {
				t.Fatalf("expected comment foreground color %v, got %v", tcell.ColorGrey, fg)
			}
			foundComment = true
			break
		}
	}
	if !foundComment {
		t.Fatalf("did not find comment character on the first line")
	}
}

func TestVerticalMovementClampsColumnToLineLength(t *testing.T) {
	sim := tcell.NewSimulationScreen("")
	if err := sim.Init(); err != nil {
		t.Fatalf("failed to init simulation screen: %v", err)
	}
	defer sim.Fini()

	termScreen := &term.TerminalScreen{
		Screen:  sim,
		Width:   10,
		Height:  5,
		CursorX: 0,
		CursorY: 0,
	}

	// Three logical lines: "ABC", "", "DEF".
	content := []byte("ABC\n\nDEF")
	e := CreateNewEditorFromOpenedFile(termScreen, "dummy.txt", content)

	done := make(chan error, 1)
	go func() {
		done <- e.Run()
	}()

	time.Sleep(10 * time.Millisecond)

	// Move cursor to column 2 (third character) on first line.
	sim.InjectKey(tcell.KeyRight, 0, tcell.ModNone)
	sim.InjectKey(tcell.KeyRight, 0, tcell.ModNone)

	time.Sleep(10 * time.Millisecond)
	if e.Terminal.CursorX != 2 || e.Terminal.CursorY != 0 {
		t.Fatalf("expected cursor at (2,0), got (%d,%d)", e.Terminal.CursorX, e.Terminal.CursorY)
	}

	// Move down to the empty second line: column should clamp to 0.
	sim.InjectKey(tcell.KeyDown, 0, tcell.ModNone)
	time.Sleep(10 * time.Millisecond)

	if e.Terminal.CursorY != 1 {
		t.Fatalf("expected cursor Y=1 after moving down to second line, got %d", e.Terminal.CursorY)
	}
	if e.Terminal.CursorX != 0 {
		t.Fatalf("expected cursor X=0 on empty line, got %d", e.Terminal.CursorX)
	}

	// Move right a few times on empty line, then down to "DEF"; column should
	// clamp to len(\"DEF\") == 3.
	for i := 0; i < 5; i++ {
		sim.InjectKey(tcell.KeyRight, 0, tcell.ModNone)
	}
	time.Sleep(10 * time.Millisecond)

	sim.InjectKey(tcell.KeyDown, 0, tcell.ModNone)
	time.Sleep(10 * time.Millisecond)

	if e.Terminal.CursorY != 2 {
		t.Fatalf("expected cursor Y=2 on third line, got %d", e.Terminal.CursorY)
	}
	if e.Terminal.CursorX != 3 {
		t.Fatalf("expected cursor X=3 (end of \"DEF\"), got %d", e.Terminal.CursorX)
	}

	// Quit editor.
	sim.InjectKey(tcell.KeyCtrlQ, 'q', tcell.ModNone)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("editor.Run returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("editor.Run did not exit in time after quit key")
	}
}

func TestSaveCurrentBufferWritesToDisk(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "test.txt")

	initial := []byte("Original")
	if err := os.WriteFile(tmpFile, initial, 0644); err != nil {
		t.Fatalf("failed to write initial temp file: %v", err)
	}

	content, err := io.LoadFileContent(tmpFile)
	if err != nil {
		t.Fatalf("failed to reload temp file: %v", err)
	}

	// No terminal needed for save.
	e := CreateNewEditorFromOpenedFile(nil, tmpFile, content)

	// Simulate an edit at the buffer level: append '!' to the only line.
	e.CurrentBuffer.InitLinesFromContent()
	newLineIdx, newColIdx := e.CurrentBuffer.InsertRuneAt(0, len("Original"), '!')
	if newLineIdx != 0 || newColIdx != len("Original")+1 {
		t.Fatalf("expected cursor at (0,%d) after insert, got (%d,%d)", len("Original")+1, newLineIdx, newColIdx)
	}
	e.CurrentBuffer.RebuildContentFromLines()
	e.CurrentBuffer.Dirty = true

	if err := e.SaveCurrentBuffer(); err != nil {
		t.Fatalf("SaveCurrentBuffer returned error: %v", err)
	}

	saved, err := io.LoadFileContent(tmpFile)
	if err != nil {
		t.Fatalf("failed to read saved file: %v", err)
	}

	if string(saved) != "Original!" {
		t.Fatalf("expected saved content %q, got %q", "Original!", string(saved))
	}

	if e.CurrentBuffer.Dirty {
		t.Fatalf("expected buffer to be clean after save")
	}
}

func TestEditorInsertsTextAtCursor(t *testing.T) {
	sim := tcell.NewSimulationScreen("")
	if err := sim.Init(); err != nil {
		t.Fatalf("failed to init simulation screen: %v", err)
	}
	defer sim.Fini()

	termScreen := &term.TerminalScreen{
		Screen:  sim,
		Width:   10,
		Height:  5,
		CursorX: 0,
		CursorY: 0,
	}

	e := CreateNewEditorFromOpenedFile(termScreen, "dummy.txt", []byte{})

	done := make(chan error, 1)
	go func() {
		done <- e.Run()
	}()

	time.Sleep(10 * time.Millisecond)

	// Type "ABC".
	sim.InjectKey(tcell.KeyRune, 'A', tcell.ModNone)
	sim.InjectKey(tcell.KeyRune, 'B', tcell.ModNone)
	sim.InjectKey(tcell.KeyRune, 'C', tcell.ModNone)

	time.Sleep(10 * time.Millisecond)

	if string(e.CurrentBuffer.Content) != "ABC" {
		t.Fatalf("expected buffer content %q, got %q", "ABC", string(e.CurrentBuffer.Content))
	}

	if !e.CurrentBuffer.Dirty {
		t.Fatalf("expected buffer to be marked dirty after typing")
	}

	// Verify it's drawn on screen too (within the text area).
	chA, _, _ := sim.Get(lineNumberGutterWidth, 0)
	chB, _, _ := sim.Get(lineNumberGutterWidth+1, 0)
	chC, _, _ := sim.Get(lineNumberGutterWidth+2, 0)
	if chA != "A" || chB != "B" || chC != "C" {
		t.Fatalf("expected 'ABC' on first row, got %q%q%q", chA, chB, chC)
	}

	// Quit editor.
	sim.InjectKey(tcell.KeyCtrlQ, 'q', tcell.ModNone)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("editor.Run returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("editor.Run did not exit in time after quit key")
	}
}

func TestTabKeyInsertsIndent(t *testing.T) {
	sim := tcell.NewSimulationScreen("")
	if err := sim.Init(); err != nil {
		t.Fatalf("failed to init simulation screen: %v", err)
	}
	defer sim.Fini()

	termScreen := &term.TerminalScreen{
		Screen:  sim,
		Width:   10,
		Height:  5,
		CursorX: 0,
		CursorY: 0,
	}

	e := CreateNewEditorFromOpenedFile(termScreen, "dummy.txt", []byte{})

	done := make(chan error, 1)
	go func() {
		done <- e.Run()
	}()

	time.Sleep(10 * time.Millisecond)

	// Press Tab to insert an indent at the beginning of the buffer.
	sim.InjectKey(tcell.KeyTab, 0, tcell.ModNone)
	time.Sleep(10 * time.Millisecond)

	if string(e.CurrentBuffer.Content) != "\t" {
		t.Fatalf("expected buffer content %q after Tab, got %q", "\t", string(e.CurrentBuffer.Content))
	}

	if !e.CurrentBuffer.Dirty {
		t.Fatalf("expected buffer to be marked dirty after Tab")
	}

	// Quit editor.
	sim.InjectKey(tcell.KeyCtrlQ, 'q', tcell.ModNone)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("editor.Run returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("editor.Run did not exit in time after quit key")
	}
}

func TestEditorEnterAndBackspace(t *testing.T) {
	sim := tcell.NewSimulationScreen("")
	if err := sim.Init(); err != nil {
		t.Fatalf("failed to init simulation screen: %v", err)
	}
	defer sim.Fini()

	termScreen := &term.TerminalScreen{
		Screen:  sim,
		Width:   10,
		Height:  5,
		CursorX: 0,
		CursorY: 0,
	}

	e := CreateNewEditorFromOpenedFile(termScreen, "dummy.txt", []byte{})

	done := make(chan error, 1)
	go func() {
		done <- e.Run()
	}()

	time.Sleep(10 * time.Millisecond)

	// Type "Hi", then Enter, then "X".
	sim.InjectKey(tcell.KeyRune, 'H', tcell.ModNone)
	sim.InjectKey(tcell.KeyRune, 'i', tcell.ModNone)
	sim.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)
	sim.InjectKey(tcell.KeyRune, 'X', tcell.ModNone)

	time.Sleep(10 * time.Millisecond)

	if string(e.CurrentBuffer.Content) != "Hi\nX" {
		t.Fatalf("expected buffer content %q, got %q", "Hi\nX", string(e.CurrentBuffer.Content))
	}

	// Backspace 'X'.
	sim.InjectKey(tcell.KeyBackspace, 0, tcell.ModNone)
	time.Sleep(10 * time.Millisecond)

	if string(e.CurrentBuffer.Content) != "Hi\n" && string(e.CurrentBuffer.Content) != "Hi" {
		t.Fatalf("expected buffer content to start with %q after backspace, got %q", "Hi", string(e.CurrentBuffer.Content))
	}

	// Quit editor.
	sim.InjectKey(tcell.KeyCtrlQ, 'q', tcell.ModNone)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("editor.Run returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("editor.Run did not exit in time after quit key")
	}
}

func TestCtrlAAndCtrlEMoveToLineBounds(t *testing.T) {
	sim := tcell.NewSimulationScreen("")
	if err := sim.Init(); err != nil {
		t.Fatalf("failed to init simulation screen: %v", err)
	}
	defer sim.Fini()

	termScreen := &term.TerminalScreen{
		Screen:  sim,
		Width:   40,
		Height:  5,
		CursorX: 0,
		CursorY: 0,
	}

	content := []byte("hello world")
	e := CreateNewEditorFromOpenedFile(termScreen, "dummy.txt", content)

	done := make(chan error, 1)
	go func() {
		done <- e.Run()
	}()

	time.Sleep(10 * time.Millisecond)

	// Move cursor somewhere in the middle.
	sim.InjectKey(tcell.KeyRight, 0, tcell.ModNone)
	sim.InjectKey(tcell.KeyRight, 0, tcell.ModNone)
	time.Sleep(10 * time.Millisecond)

	if termScreen.CursorX == 0 {
		t.Fatalf("expected cursor to move right before ctrl+a test")
	}

	// Ctrl+A should jump to start of line.
	sim.InjectKey(tcell.KeyCtrlA, 0, tcell.ModNone)
	time.Sleep(10 * time.Millisecond)
	if termScreen.CursorX != 0 {
		t.Fatalf("expected cursor at start of line after Ctrl+A, got %d", termScreen.CursorX)
	}

	// Ctrl+E should jump to end of line.
	sim.InjectKey(tcell.KeyCtrlE, 0, tcell.ModNone)
	time.Sleep(10 * time.Millisecond)
	if termScreen.CursorX != len([]rune("hello world")) {
		t.Fatalf("expected cursor at end of line after Ctrl+E, got %d", termScreen.CursorX)
	}

	// Quit editor.
	sim.InjectKey(tcell.KeyCtrlQ, 'q', tcell.ModNone)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("editor.Run returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("editor.Run did not exit in time after quit key")
	}
}

func TestCtrlDotAndCommaMoveByWord(t *testing.T) {
	sim := tcell.NewSimulationScreen("")
	if err := sim.Init(); err != nil {
		t.Fatalf("failed to init simulation screen: %v", err)
	}
	defer sim.Fini()

	termScreen := &term.TerminalScreen{
		Screen:  sim,
		Width:   40,
		Height:  5,
		CursorX: 0,
		CursorY: 0,
	}

	content := []byte("hello  world")
	e := CreateNewEditorFromOpenedFile(termScreen, "dummy.txt", content)

	done := make(chan error, 1)
	go func() {
		done <- e.Run()
	}()

	time.Sleep(10 * time.Millisecond)

	// Ctrl+. should jump to the start of the next word ("world").
	sim.InjectKey(tcell.KeyRune, '.', tcell.ModCtrl)
	time.Sleep(10 * time.Millisecond)
	if termScreen.CursorX != 7 {
		t.Fatalf("expected cursor at start of next word (7), got %d", termScreen.CursorX)
	}

	// Move to end of line, then Ctrl+, should jump back to start of "world".
	sim.InjectKey(tcell.KeyCtrlE, 0, tcell.ModNone)
	time.Sleep(10 * time.Millisecond)

	sim.InjectKey(tcell.KeyRune, ',', tcell.ModCtrl)
	time.Sleep(10 * time.Millisecond)
	if termScreen.CursorX != 7 {
		t.Fatalf("expected cursor at start of previous word (7), got %d", termScreen.CursorX)
	}

	// Quit editor.
	sim.InjectKey(tcell.KeyCtrlQ, 'q', tcell.ModNone)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("editor.Run returned error: %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("editor.Run did not exit in time after quit key")
	}
}
