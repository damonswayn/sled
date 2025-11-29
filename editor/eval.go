package editor

import (
	"fmt"
	"os/exec"
)

// runSlangEval runs the external "slang" binary on the current file and
// captures its output for display as an overlay. It does not modify the
// buffer content.
func (e *Editor) runSlangEval() {
	if e.CurrentBuffer == nil || e.CurrentBuffer.FilePath == "" {
		e.evalOutput = "No file to run"
		e.showEvalOutput = true
		return
	}

	// If the buffer is dirty, save it first so the file on disk reflects the
	// current content, but this will not dirty the buffer.
	if e.CurrentBuffer.Dirty {
		if err := e.SaveCurrentBuffer(); err != nil {
			e.evalOutput = fmt.Sprintf("Failed to save before run: %v", err)
			e.showEvalOutput = true
			return
		}
	}

	cmd := exec.Command("slang", e.CurrentBuffer.FilePath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		if len(out) > 0 {
			e.evalOutput = string(out)
		} else {
			e.evalOutput = fmt.Sprintf("slang error: %v", err)
		}
	} else {
		e.evalOutput = string(out)
	}

	e.showEvalOutput = true
}
