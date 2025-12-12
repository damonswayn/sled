package main

import (
	"os"
	"path/filepath"
	"sled/editor"
	"sled/io"
	"testing"
)

func TestPrepareInitialFileCreatesMissingFile(t *testing.T) {
	tmpDir := t.TempDir()
	target := filepath.Join(tmpDir, "new_file.txt")

	path, content, err := prepareInitialFile([]string{target})
	if err != nil {
		t.Fatalf("prepareInitialFile returned error: %v", err)
	}

	if path != target {
		t.Fatalf("expected path %q, got %q", target, path)
	}

	if len(content) != 0 {
		t.Fatalf("expected empty content for new file, got %q", string(content))
	}

	if !io.DoesFileExist(path) {
		t.Fatalf("expected file %q to be created", path)
	}

	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read created file: %v", err)
	}
	if len(data) != 0 {
		t.Fatalf("expected created file to be empty, got %q", string(data))
	}
}

func TestPrepareInitialFileWithNoArgsProvidesUntitledPathAndSaves(t *testing.T) {
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatalf("failed to get cwd: %v", err)
	}
	defer func() {
		if chdirErr := os.Chdir(origDir); chdirErr != nil {
			t.Fatalf("failed to restore cwd: %v", chdirErr)
		}
	}()

	tmpDir := t.TempDir()
	if err := os.Chdir(tmpDir); err != nil {
		t.Fatalf("failed to chdir to temp dir: %v", err)
	}

	path, content, err := prepareInitialFile([]string{})
	if err != nil {
		t.Fatalf("prepareInitialFile returned error: %v", err)
	}

	rawExpected := filepath.Join(tmpDir, "untitled")
	expectedDir, err := filepath.EvalSymlinks(filepath.Dir(rawExpected))
	if err != nil {
		t.Fatalf("failed to resolve expected dir: %v", err)
	}
	pathDir, err := filepath.EvalSymlinks(filepath.Dir(path))
	if err != nil {
		t.Fatalf("failed to resolve path dir: %v", err)
	}
	if filepath.Join(pathDir, "untitled") != filepath.Join(expectedDir, "untitled") {
		t.Fatalf("expected default path under %q, got %q", expectedDir, path)
	}
	if len(content) != 0 {
		t.Fatalf("expected empty initial content for untitled buffer")
	}
	if io.DoesFileExist(path) {
		t.Fatalf("did not expect untitled path %q to exist yet", path)
	}

	// Wire up an editor and ensure saving writes the file.
	e := editor.CreateNewEditorFromOpenedFile(nil, path, content)
	e.CurrentBuffer.Content = []byte("hello, world")
	e.CurrentBuffer.InitLinesFromContent()
	e.CurrentBuffer.Dirty = true

	if err := e.SaveCurrentBuffer(); err != nil {
		t.Fatalf("SaveCurrentBuffer returned error: %v", err)
	}

	saved, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to read saved file: %v", err)
	}
	if string(saved) != "hello, world" {
		t.Fatalf("expected saved content %q, got %q", "hello, world", string(saved))
	}
}
