package editor

import (
	"fmt"
	"unicode/utf8"

	"github.com/gdamore/tcell/v2"
)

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
		if e.showEvalOutput {
			e.drawEvalOutput(defStyle)
		}
		e.drawModeline(defStyle)
		// Cursor is positioned in the text area to the right of the gutter.
		screen.ShowCursor(lineNumberGutterWidth+e.Terminal.CursorX, e.Terminal.CursorY)
		screen.Show()

		ev := screen.PollEvent()
		switch ev := ev.(type) {
		case *tcell.EventKey:
			// If evaluation output is visible, clear it on the next key press,
			// but still allow the key to be processed normally.
			if e.showEvalOutput {
				e.showEvalOutput = false
				e.evalOutput = ""
			}
			if e.mode == modeNormal {
				switch ev.Key() {
				case tcell.KeyCtrlQ:
					// Quit editor.
					return nil
				case tcell.KeyCtrlA:
					e.moveCursorLineStart()
				case tcell.KeyCtrlE:
					e.moveCursorLineEnd()
				case tcell.KeyCtrlS:
					if err := e.SaveCurrentBuffer(); err != nil {
						e.setStatusf("Save failed: %v", err)
					}
				case tcell.KeyCtrlR:
					e.runSlangEval()
				case tcell.KeyCtrlN:
					// Enter new-file command mode.
					e.mode = modeNewFile
					e.commandInput = ""
				case tcell.KeyCtrlW:
					// Enter close-buffer command mode.
					e.mode = modeCloseBuffer
					e.commandInput = ""
				case tcell.KeyCtrlO:
					// Enter open-file command mode.
					e.mode = modeOpenFile
					e.commandInput = ""
				case tcell.KeyCtrlB:
					// Enter buffer-switch command mode.
					e.mode = modeSwitchBuffer
					e.commandInput = ""
				case tcell.KeyUp:
					e.moveCursorVertical(-1)
				case tcell.KeyDown:
					e.moveCursorVertical(1)
				case tcell.KeyTab:
					// Insert a tab character as an indent.
					e.insertRuneAtCursor('\t')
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
						if ev.Modifiers()&tcell.ModCtrl != 0 {
							switch r {
							case '.':
								e.moveCursorWordForward()
							case ',':
								e.moveCursorWordBackward()
							case 'a':
								e.moveCursorLineStart()
							case 'e':
								e.moveCursorLineEnd()
							default:
								// Ignore other ctrl+rune combos.
							}
							break
						}
						e.insertRuneAtCursor(r)
					}
				default:
					// Ignore other keys in normal mode.
				}
			} else {
				// Command modes: interpret key events as input for the command line.
				switch ev.Key() {
				case tcell.KeyEscape:
					// Cancel command.
					e.mode = modeNormal
					e.commandInput = ""
				case tcell.KeyEnter:
					// Execute the current command via the command table.
					if cmd, ok := editorCommands[e.mode]; ok && cmd.exec != nil {
						cmd.exec(e)
					}
				case tcell.KeyBackspace, tcell.KeyBackspace2:
					// Delete last rune from command input.
					if len(e.commandInput) > 0 {
						_, size := utf8.DecodeLastRuneInString(e.commandInput)
						if size > 0 && size <= len(e.commandInput) {
							e.commandInput = e.commandInput[:len(e.commandInput)-size]
						}
					}
				case tcell.KeyRune:
					r := ev.Rune()
					if r != 0 {
						e.commandInput += string(r)
					}
				default:
					// Ignore other keys in command mode.
				}
			}
		case *tcell.EventResize:
			w, h := ev.Size()
			e.Terminal.Resize(w, h)
		}
	}
}
