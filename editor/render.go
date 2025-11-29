package editor

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/gdamore/tcell/v2"
)

// Width (in terminal cells) reserved for the line-number sidebar (gutter).
const lineNumberGutterWidth = 4

// drawCurrentBuffer renders the current buffer's content to the screen,
// clipping to the visible terminal area. Lines longer than the terminal width
// are soft-wrapped onto subsequent rows.
func (e *Editor) drawCurrentBuffer(style tcell.Style) {
	if e.CurrentBuffer == nil || e.Terminal == nil || e.Terminal.Screen == nil {
		return
	}

	screen := e.Terminal.Screen

	contentHeight := e.contentHeight()
	if contentHeight <= 0 {
		return
	}

	visualY := 0
	top := e.TopLine
	bottom := e.TopLine + contentHeight
	contentWidth := e.textAreaWidth()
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
		if e.shouldHighlightAsSlang() {
			runes, styles = highlightSlangLine(text, style)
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

// drawEvalOutput overlays the last evaluation output onto the content area
// without modifying the underlying buffer.
func (e *Editor) drawEvalOutput(base tcell.Style) {
	if !e.showEvalOutput || e.Terminal == nil || e.Terminal.Screen == nil {
		return
	}

	screen := e.Terminal.Screen
	width := e.Terminal.Width
	contentHeight := e.contentHeight() // keep last row for modeline
	if contentHeight <= 0 {
		return
	}

	lines := strings.Split(e.evalOutput, "\n")
	style := base.Foreground(tcell.ColorBlack).Background(tcell.ColorYellow)

	for y := 0; y < contentHeight && y < len(lines); y++ {
		line := lines[y]
		runes := []rune(line)
		if len(runes) > width {
			runes = runes[:width]
		}

		for x := 0; x < width; x++ {
			ch := ' '
			if x < len(runes) {
				ch = runes[x]
			}
			screen.SetContent(x, y, ch, nil, style)
		}
	}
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
	style := base.Foreground(tcell.ColorBlack).Background(tcell.ColorLightGrey)

	// Command modes: show a simple prompt with the current command input.
	if e.mode != modeNormal {
		if cmd, ok := editorCommands[e.mode]; ok {
			text := fmt.Sprintf(" %s %s", cmd.prompt, e.commandInput)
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
			for x, r := range runes {
				screen.SetContent(x, y, r, nil, style)
			}
			return
		}
	}

	// Normal mode: gather status information.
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

	bufID := 0
	if e.CurrentBuffer != nil {
		bufID = e.CurrentBuffer.BufferId
	}

	text := fmt.Sprintf(" [%d] %s %s  %s ", bufID, filename, dirty, lineText)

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

	for x, r := range runes {
		screen.SetContent(x, y, r, nil, style)
	}
}
