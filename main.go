package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sled/editor"
	"sled/io"
	"sled/term"
)

func main() {
	argsList := os.Args[1:]

	filePath, content, err := prepareInitialFile(argsList)
	if err != nil {
		_, err := fmt.Fprintf(os.Stderr, "failed to prepare file: %v\n", err)
		if err != nil {
			return
		}
		os.Exit(1)
	}

	ts, err := term.CreateNewTerminalScreen()
	if err != nil {
		_, err := fmt.Fprintf(os.Stderr, "failed to create terminal screen: %v\n", err)
		if err != nil {
			return
		}
		os.Exit(1)
	}
	defer ts.Fini()

	e := editor.CreateNewEditorFromOpenedFile(ts, filePath, content)

	if err := e.Run(); err != nil {
		_, err := fmt.Fprintf(os.Stderr, "editor error: %v\n", err)
		if err != nil {
			return
		}
		os.Exit(1)
	}
}

// prepareInitialFile handles CLI argument parsing and ensures we have a usable
// file path and initial content for the editor. It supports three cases:
//   - No arguments: return a new empty "untitled" path without creating it.
//   - Existing file: load its contents.
//   - Missing file: create an empty file on disk, then load it.
func prepareInitialFile(args []string) (string, []byte, error) {
	if len(args) == 0 {
		return defaultNewFilePath()
	}

	canonicalFilePath, err := io.CanonicalisePath(args[0])
	if err != nil {
		return "", nil, fmt.Errorf("canonicalising path: %w", err)
	}

	if !io.DoesFileExist(canonicalFilePath) {
		// Ensure the parent directory exists before creating the file.
		if err := os.MkdirAll(filepath.Dir(canonicalFilePath), 0755); err != nil {
			return "", nil, fmt.Errorf("creating parent directory for %q: %w", canonicalFilePath, err)
		}
		if err := io.SaveFileContent(canonicalFilePath, []byte{}); err != nil {
			return "", nil, fmt.Errorf("creating file %q: %w", canonicalFilePath, err)
		}
	}

	content, err := io.LoadFileContent(canonicalFilePath)
	if err != nil {
		return "", nil, fmt.Errorf("loading file content: %w", err)
	}

	return canonicalFilePath, content, nil
}

// defaultNewFilePath picks a unique "untitled" filename in the current working
// directory without touching the filesystem, so the file is only created on
// save.
func defaultNewFilePath() (string, []byte, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return "", nil, fmt.Errorf("getting current directory: %w", err)
	}

	base := "untitled"
	for i := 0; i < 1000; i++ {
		name := base
		if i > 0 {
			name = fmt.Sprintf("%s-%d", base, i)
		}
		candidate := filepath.Join(cwd, name)
		if !io.DoesFileExist(candidate) {
			// Canonicalise to resolve any symlinks in the cwd.
			canon, err := io.CanonicalisePath(candidate)
			if err != nil {
				return "", nil, fmt.Errorf("canonicalising default path %q: %w", candidate, err)
			}
			return canon, []byte{}, nil
		}
	}

	return "", nil, fmt.Errorf("could not find free untitled filename in %s", cwd)
}
