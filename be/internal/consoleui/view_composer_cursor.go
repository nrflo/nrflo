package consoleui

import (
	"charm.land/bubbles/v2/textarea"
	"charm.land/lipgloss/v2"
)

// composerCursorColor is the light-gray block Claude Code's prompt uses.
var composerCursorColor = lipgloss.Color("250")

// styleComposerCursor makes the composer's virtual cursor a steady
// (non-blinking) light-gray block.
func styleComposerCursor(input *textarea.Model) {
	styles := input.Styles()
	styles.Cursor.Blink = false
	styles.Cursor.Color = composerCursorColor
	input.SetStyles(styles)
}
