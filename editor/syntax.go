package editor

import (
	"strings"
	"unicode"

	"github.com/gdamore/tcell/v2"
)

// Simple slang syntax highlighting configuration.
var slangKeywords = map[string]struct{}{
	"let": {}, "for": {}, "while": {}, "if": {}, "else": {}, "return": {}, "fn": {}, "function": {}, "namespace": {}, "import": {},
}

// shouldHighlightAsSlang reports whether the current buffer should be
// highlighted using simple slang syntax rules.
func (e *Editor) shouldHighlightAsSlang() bool {
	if e.CurrentBuffer == nil {
		return false
	}
	return strings.HasSuffix(e.CurrentBuffer.FilePath, ".sl")
}

// highlightSlangLine tokenises a single line of slang source into runes and
// per-rune styles. It supports basic keywords, comments (//...), strings, and
// numbers.
func highlightSlangLine(text string, base tcell.Style) ([]rune, []tcell.Style) {
	runes := []rune(text)
	if len(runes) == 0 {
		return runes, nil
	}

	styles := make([]tcell.Style, len(runes))
	for i := range styles {
		styles[i] = base
	}

	keywordStyle := base.Foreground(tcell.ColorYellow)
	commentStyle := base.Foreground(tcell.ColorGrey)
	stringStyle := base.Foreground(tcell.ColorGreen)
	numberStyle := base.Foreground(tcell.ColorLightBlue)

	i := 0
	for i < len(runes) {
		ch := runes[i]

		// Line comment: //...
		if ch == '/' && i+1 < len(runes) && runes[i+1] == '/' {
			for j := i; j < len(runes); j++ {
				styles[j] = commentStyle
			}
			break
		}

		// String literal starting with "
		if ch == '"' {
			styles[i] = stringStyle
			i++
			for i < len(runes) {
				styles[i] = stringStyle
				if runes[i] == '"' {
					i++
					break
				}
				i++
			}
			continue
		}

		// Identifier or keyword.
		if unicode.IsLetter(ch) || ch == '_' {
			start := i
			i++
			for i < len(runes) && (unicode.IsLetter(runes[i]) || unicode.IsDigit(runes[i]) || runes[i] == '_') {
				i++
			}
			word := string(runes[start:i])
			if _, ok := slangKeywords[word]; ok {
				for j := start; j < i; j++ {
					styles[j] = keywordStyle
				}
			}
			continue
		}

		// Number literal (simple decimal).
		if unicode.IsDigit(ch) {
			start := i
			i++
			for i < len(runes) && unicode.IsDigit(runes[i]) {
				i++
			}
			for j := start; j < i; j++ {
				styles[j] = numberStyle
			}
			continue
		}

		i++
	}

	return runes, styles
}
