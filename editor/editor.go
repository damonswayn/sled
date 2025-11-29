package editor

import (
	"errors"
	"fmt"
	"path/filepath"
	"sled/buffer"
	appio "sled/io"
	"sled/term"
	"strconv"
	"strings"
)

const InitialBufferId = 1

type editorMode int

const (
	modeNormal editorMode = iota
	modeOpenFile
	modeSwitchBuffer
	modeNewFile
	modeCloseBuffer
)

type editorCommand struct {
	prompt string
	exec   func(*Editor)
}

var editorCommands = map[editorMode]editorCommand{
	modeOpenFile: {
		prompt: "Open file:",
		exec: func(e *Editor) {
			e.executeOpenFileCommand()
		},
	},
	modeSwitchBuffer: {
		prompt: "Switch buffer ID:",
		exec: func(e *Editor) {
			e.executeSwitchBufferCommand()
		},
	},
	modeNewFile: {
		prompt: "New file:",
		exec: func(e *Editor) {
			e.executeNewFileCommand()
		},
	},
	modeCloseBuffer: {
		prompt: "Close buffer ID:",
		exec: func(e *Editor) {
			e.executeCloseBufferCommand()
		},
	},
}

type Editor struct {
	LastBufferId   int
	Buffers        *buffer.BufferList
	CurrentBuffer  *buffer.Buffer
	Terminal       *term.TerminalScreen
	TopLine        int        // index of the first visual line currently displayed
	mode           editorMode // current editor mode (normal, command, etc.)
	commandInput   string     // input buffer for command modes (open/switch)
	evalOutput     string     // last evaluation output from slang
	showEvalOutput bool       // whether evaluation output overlay is visible
	statusMessage  string     // last status or error message for the modeline
}

// contentHeight returns the number of rows available for buffer content,
// excluding the modeline.
func (e *Editor) contentHeight() int {
	if e == nil || e.Terminal == nil {
		return 0
	}
	h := e.Terminal.Height - 1
	if h < 0 {
		return 0
	}
	return h
}

// textAreaWidth returns the number of columns available for text, excluding
// the gutter.
func (e *Editor) textAreaWidth() int {
	if e == nil || e.Terminal == nil {
		return 0
	}
	w := e.Terminal.Width - lineNumberGutterWidth
	if w < 0 {
		return 0
	}
	return w
}

// setStatusf formats and stores a status or error message to be displayed in
// the modeline.
func (e *Editor) setStatusf(format string, args ...interface{}) {
	if e == nil {
		return
	}
	e.statusMessage = fmt.Sprintf(format, args...)
}

func (e *Editor) GetCurrentBuffer() *buffer.Buffer {
	return e.CurrentBuffer
}

func (e *Editor) CreateAndSwapToBufferFromFile(filePath string, content []byte) (*buffer.Buffer, error) {
	b := &buffer.Buffer{
		BufferId:   e.LastBufferId + 1,
		BufferName: filePath,
		FilePath:   filePath,
		Content:    content,
	}
	b.InitLinesFromContent()

	e.LastBufferId++
	e.Buffers.AddBuffer(b)
	e.CurrentBuffer = b

	return b, nil
}

func (e *Editor) SwapBufferByName(bufferName string) (*buffer.Buffer, error) {
	buff := e.Buffers.GetBufferByName(bufferName)

	if buff != nil {
		e.CurrentBuffer = buff
	} else {
		return nil, errors.New("buffer not found")
	}

	return buff, nil
}

func CreateNewEditorFromOpenedFile(term *term.TerminalScreen, filePath string, content []byte) *Editor {
	buffList := &buffer.BufferList{}
	buff := &buffer.Buffer{
		BufferId:   InitialBufferId,
		BufferName: filePath,
		FilePath:   filePath,
		Content:    content,
	}
	buff.InitLinesFromContent()
	buffList.AddBuffer(buff)

	return &Editor{
		LastBufferId:  InitialBufferId,
		Buffers:       buffList,
		CurrentBuffer: buff,
		Terminal:      term,
		mode:          modeNormal,
		commandInput:  "",
	}
}

// Run is implemented in run.go.

// drawCurrentBuffer is implemented in render.go.

// SaveCurrentBuffer, editing helpers, and cursor movement are implemented in edit.go.

// executeOpenFileCommand attempts to open a new file from the current
// commandInput (used in open-file command mode) and create/swap to a new
// buffer for it.
func (e *Editor) executeOpenFileCommand() {
	input := strings.TrimSpace(e.commandInput)
	e.commandInput = ""
	e.mode = modeNormal

	if input == "" {
		return
	}

	canon, err := appio.CanonicalisePath(input)
	if err != nil {
		e.setStatusf("Open failed: could not canonicalise %q: %v", input, err)
		return
	}

	if !appio.DoesFileExist(canon) {
		e.setStatusf("Open failed: file %q does not exist", canon)
		return
	}

	data, err := appio.LoadFileContent(canon)
	if err != nil {
		e.setStatusf("Open failed: could not load %q: %v", canon, err)
		return
	}

	if e.Buffers == nil {
		e.Buffers = &buffer.BufferList{}
	}

	if _, err := e.CreateAndSwapToBufferFromFile(canon, data); err != nil {
		e.setStatusf("Open failed: could not create buffer for %q: %v", canon, err)
		return
	}
}

// executeSwitchBufferCommand switches the current buffer based on the numeric
// buffer ID typed into commandInput (used in switch-buffer command mode).
func (e *Editor) executeSwitchBufferCommand() {
	input := strings.TrimSpace(e.commandInput)
	e.commandInput = ""
	e.mode = modeNormal

	if input == "" || e.Buffers == nil {
		return
	}

	id, err := strconv.Atoi(input)
	if err != nil {
		e.setStatusf("Switch failed: invalid buffer id %q", input)
		return
	}

	buff := e.Buffers.GetBufferById(id)
	if buff == nil {
		e.setStatusf("Switch failed: buffer with id %d not found", id)
		return
	}

	e.CurrentBuffer = buff
	// Move cursor to start of buffer when switching.
	e.repositionCursor(0, 0)
}

// executeNewFileCommand attempts to create a new empty file at the given path
// (from commandInput), and opens it in a new buffer.
func (e *Editor) executeNewFileCommand() {
	input := strings.TrimSpace(e.commandInput)
	e.commandInput = ""
	e.mode = modeNormal

	if input == "" {
		return
	}

	absPath, err := filepath.Abs(filepath.Clean(input))
	if err != nil {
		e.setStatusf("New file failed: could not resolve %q: %v", input, err)
		return
	}

	// Attempt to create/truncate the file with empty content.
	if err := appio.SaveFileContent(absPath, []byte{}); err != nil {
		e.setStatusf("New file failed: could not create %q: %v", absPath, err)
		return
	}

	if e.Buffers == nil {
		e.Buffers = &buffer.BufferList{}
	}

	if _, err := e.CreateAndSwapToBufferFromFile(absPath, []byte{}); err != nil {
		e.setStatusf("New file failed: could not create buffer for %q: %v", absPath, err)
		return
	}
}

// executeCloseBufferCommand closes the buffer with the given ID (from
// commandInput) and removes it from the buffer list. If the closed buffer is
// the current one, another buffer is selected if available.
func (e *Editor) executeCloseBufferCommand() {
	input := strings.TrimSpace(e.commandInput)
	e.commandInput = ""
	e.mode = modeNormal

	if input == "" || e.Buffers == nil {
		return
	}

	id, err := strconv.Atoi(input)
	if err != nil {
		e.setStatusf("Close failed: invalid buffer id %q", input)
		return
	}

	// Find the buffer before removing it so we can check if it was current.
	buff := e.Buffers.GetBufferById(id)
	if buff == nil {
		e.setStatusf("Close failed: buffer with id %d not found", id)
		return
	}

	// Remove from list.
	e.Buffers.RemoveBufferById(id)

	// If there are no more buffers, clear current buffer.
	if len(e.Buffers.Buffers) == 0 {
		e.CurrentBuffer = nil
		return
	}

	// If we closed the current buffer, switch to the first remaining buffer.
	if e.CurrentBuffer == buff {
		e.CurrentBuffer = e.Buffers.Buffers[0]
		e.repositionCursor(0, 0)
	}
}

// drawModeline is implemented in render.go.
