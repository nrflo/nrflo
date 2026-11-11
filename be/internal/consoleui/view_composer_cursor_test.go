package consoleui

import (
	"testing"

	"charm.land/bubbles/v2/textarea"
)

func TestStyleComposerCursor_SteadyGrayBlock(t *testing.T) {
	t.Parallel()
	input := textarea.New()
	styleComposerCursor(&input)
	got := input.Styles().Cursor
	if got.Blink {
		t.Error("composer cursor must not blink")
	}
	if got.Color != composerCursorColor {
		t.Errorf("cursor color = %v, want %v", got.Color, composerCursorColor)
	}
}
