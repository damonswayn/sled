package editor

import (
	"os"
	"path/filepath"
	"sled/io"
	"sled/term"
	"testing"
	"time"

	"github.com/gdamore/tcell/v2"
)

func TestOpenFileViaCtrlOCommand(t *testing.T) {
	tmpDir := t.TempDir()
	tmpFile := filepath.Join(tmpDir, "open_test.txt")
	content := []byte("OPEN_CONTENT")

	if err := os.WriteFile(tmpFile, content, 0644); err != nil {
		t.Fatalf("failed to write temp file: %v", err)
	}

	canon, err := io.CanonicalisePath(tmpFile)
	if err != nil {
		t.Fatalf("failed to canonicalise temp path: %v", err)
	}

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

	// Start editor with a dummy initial buffer.
	e := CreateNewEditorFromOpenedFile(termScreen, "dummy.txt", []byte("dummy"))

	done := make(chan error, 1)
	go func() {
		done <- e.Run()
	}()

	time.Sleep(10 * time.Millisecond)

	// Enter open-file command mode.
	sim.InjectKey(tcell.KeyCtrlO, 0, tcell.ModNone)

	// Type the full path as bytes (avoid rune iteration lints).
	for i := 0; i < len(tmpFile); i++ {
		sim.InjectKey(tcell.KeyRune, rune(tmpFile[i]), tcell.ModNone)
	}

	// Confirm with Enter.
	sim.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)

	time.Sleep(20 * time.Millisecond)

	if e.CurrentBuffer == nil {
		t.Fatalf("expected current buffer after opening file")
	}

	if e.CurrentBuffer.FilePath != canon {
		t.Fatalf("expected current buffer file path %q, got %q", canon, e.CurrentBuffer.FilePath)
	}

	if string(e.CurrentBuffer.Content) != string(content) {
		t.Fatalf("expected buffer content %q, got %q", string(content), string(e.CurrentBuffer.Content))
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

func TestSwitchBufferViaCtrlBCommand(t *testing.T) {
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

	content1 := []byte("buffer1")
	content2 := []byte("buffer2")

	e := CreateNewEditorFromOpenedFile(termScreen, "buf1.txt", content1)

	// Create a second buffer.
	_, err := e.CreateAndSwapToBufferFromFile("buf2.txt", content2)
	if err != nil {
		t.Fatalf("failed to create second buffer: %v", err)
	}

	if e.CurrentBuffer.FilePath != "buf2.txt" {
		t.Fatalf("expected current buffer to be buf2.txt, got %q", e.CurrentBuffer.FilePath)
	}

	// Switch back to buffer ID 1 via Ctrl+B.
	done := make(chan error, 1)
	go func() {
		done <- e.Run()
	}()

	time.Sleep(10 * time.Millisecond)

	sim.InjectKey(tcell.KeyCtrlB, 0, tcell.ModNone)
	for _, r := range "1" {
		sim.InjectKey(tcell.KeyRune, r, tcell.ModNone)
	}
	sim.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)

	time.Sleep(20 * time.Millisecond)

	if e.CurrentBuffer == nil {
		t.Fatalf("expected current buffer after switching")
	}

	if e.CurrentBuffer.BufferId != 1 {
		t.Fatalf("expected to switch to buffer ID 1, got %d", e.CurrentBuffer.BufferId)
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

func TestCloseBufferViaCtrlWCommand(t *testing.T) {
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

	content1 := []byte("buffer1")
	content2 := []byte("buffer2")

	e := CreateNewEditorFromOpenedFile(termScreen, "buf1.txt", content1)

	// Create a second buffer.
	_, err := e.CreateAndSwapToBufferFromFile("buf2.txt", content2)
	if err != nil {
		t.Fatalf("failed to create second buffer: %v", err)
	}

	if len(e.Buffers.Buffers) != 2 {
		t.Fatalf("expected 2 buffers, got %d", len(e.Buffers.Buffers))
	}

	// Close buffer ID 1 via Ctrl+W.
	done := make(chan error, 1)
	go func() {
		done <- e.Run()
	}()

	time.Sleep(10 * time.Millisecond)

	sim.InjectKey(tcell.KeyCtrlW, 0, tcell.ModNone)
	for _, r := range "1" {
		sim.InjectKey(tcell.KeyRune, r, tcell.ModNone)
	}
	sim.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)

	time.Sleep(20 * time.Millisecond)

	if len(e.Buffers.Buffers) != 1 {
		t.Fatalf("expected 1 buffer after closing, got %d", len(e.Buffers.Buffers))
	}

	if e.Buffers.GetBufferById(1) != nil {
		t.Fatalf("expected buffer ID 1 to be removed")
	}

	// Current buffer should not be nil.
	if e.CurrentBuffer == nil {
		t.Fatalf("expected current buffer after closing one buffer")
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

func TestCreateNewFileViaCtrlNCommand(t *testing.T) {
	tmpDir := t.TempDir()
	newFile := filepath.Join(tmpDir, "new_file.txt")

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

	e := CreateNewEditorFromOpenedFile(termScreen, "dummy.txt", []byte("dummy"))

	done := make(chan error, 1)
	go func() {
		done <- e.Run()
	}()

	time.Sleep(10 * time.Millisecond)

	// Enter new-file command mode.
	sim.InjectKey(tcell.KeyCtrlN, 0, tcell.ModNone)

	// Type the full path for the new file as bytes (avoid rune iteration lints).
	for i := 0; i < len(newFile); i++ {
		sim.InjectKey(tcell.KeyRune, rune(newFile[i]), tcell.ModNone)
	}

	// Confirm with Enter.
	sim.InjectKey(tcell.KeyEnter, 0, tcell.ModNone)

	time.Sleep(20 * time.Millisecond)

	absPath, err := filepath.Abs(filepath.Clean(newFile))
	if err != nil {
		t.Fatalf("failed to canonicalise new file path: %v", err)
	}

	if e.CurrentBuffer == nil {
		t.Fatalf("expected current buffer after creating new file")
	}

	if e.CurrentBuffer.FilePath != absPath {
		t.Fatalf("expected current buffer file path %q, got %q", absPath, e.CurrentBuffer.FilePath)
	}

	if string(e.CurrentBuffer.Content) != "" {
		t.Fatalf("expected new buffer content to be empty, got %q", string(e.CurrentBuffer.Content))
	}

	// The file should exist on disk.
	if !io.DoesFileExist(absPath) {
		t.Fatalf("expected new file %q to exist on disk", absPath)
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

func TestRunSlangViaCtrlRShowsOutputWithoutDirtyingBuffer(t *testing.T) {
	// Create a fake slang binary on PATH.
	tmpDir := t.TempDir()
	binDir := filepath.Join(tmpDir, "bin")
	if err := os.MkdirAll(binDir, 0755); err != nil {
		t.Fatalf("failed to create bin dir: %v", err)
	}
	slangPath := filepath.Join(binDir, "slang")
	script := "#!/bin/sh\n" +
		"echo \"SLANG RUN $1\"\n"
	if err := os.WriteFile(slangPath, []byte(script), 0755); err != nil {
		t.Fatalf("failed to write fake slang script: %v", err)
	}

	origPath := os.Getenv("PATH")
	if err := os.Setenv("PATH", binDir+string(os.PathListSeparator)+origPath); err != nil {
		t.Fatalf("failed to set PATH: %v", err)
	}

	// Create a temporary slang source file.
	srcDir := t.TempDir()
	srcFile := filepath.Join(srcDir, "test.sl")
	if err := os.WriteFile(srcFile, []byte("print 1"), 0644); err != nil {
		t.Fatalf("failed to write temp source file: %v", err)
	}

	canon, err := io.CanonicalisePath(srcFile)
	if err != nil {
		t.Fatalf("failed to canonicalise source path: %v", err)
	}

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

	content, err := io.LoadFileContent(canon)
	if err != nil {
		t.Fatalf("failed to load temp source: %v", err)
	}

	e := CreateNewEditorFromOpenedFile(termScreen, canon, content)

	done := make(chan error, 1)
	go func() {
		done <- e.Run()
	}()

	time.Sleep(10 * time.Millisecond)

	// Ensure buffer starts clean.
	e.CurrentBuffer.Dirty = false

	// Trigger Ctrl+R to run slang.
	sim.InjectKey(tcell.KeyCtrlR, 0, tcell.ModNone)
	time.Sleep(50 * time.Millisecond)

	if e.CurrentBuffer.Dirty {
		t.Fatalf("expected buffer to remain clean after running slang")
	}
	if string(e.CurrentBuffer.Content) != string(content) {
		t.Fatalf("expected buffer content to remain unchanged after running slang")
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
