package main

import (
	"fmt"
	"os"
	"sled/editor"
	"sled/io"
	"sled/term"
)

func main() {
	argsList := os.Args[1:]
	if len(argsList) == 0 {
		_, err := fmt.Fprintln(os.Stderr, "usage: sled <file>")
		if err != nil {
			return
		}
		os.Exit(1)
	}

	canonicalFilePath, err := io.CanonicalisePath(argsList[0])
	if err != nil {
		_, err := fmt.Fprintf(os.Stderr, "failed to canonicalise path: %v\n", err)
		if err != nil {
			return
		}
		os.Exit(1)
	}

	if !io.DoesFileExist(canonicalFilePath) {
		_, err := fmt.Fprintf(os.Stderr, "%s does not exist\n", canonicalFilePath)
		if err != nil {
			return
		}
		os.Exit(1)
	}

	content, err := io.LoadFileContent(canonicalFilePath)
	if err != nil {
		_, err := fmt.Fprintf(os.Stderr, "failed to load file content: %v\n", err)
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

	e := editor.CreateNewEditorFromOpenedFile(ts, canonicalFilePath, content)

	if err := e.Run(); err != nil {
		_, err := fmt.Fprintf(os.Stderr, "editor error: %v\n", err)
		if err != nil {
			return
		}
		os.Exit(1)
	}
}
