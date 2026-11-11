package consoleui

import (
	"strings"
	"unicode"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

// span is one inline run of plain text with its fully-resolved style. Styles
// are resolved per leaf (never nested Render calls) so an inner reset can't
// cancel an outer color, and each wrapped line is styled on its own so no
// SGR state has to survive a newline.
type span struct {
	text  string
	style lipgloss.Style
}

// hardBreak is the sentinel span text for a markdown hard line break.
const hardBreak = "\n"

type atom struct {
	text  string
	style lipgloss.Style
	width int
}

// wrapSpans word-wraps spans to width, collapsing runs of whitespace to one
// space and hard-splitting words wider than width. Returns styled lines.
func wrapSpans(spans []span, width int) []string {
	width = max(1, width)
	var lines []string
	var line []atom
	lineW := 0
	var word []atom
	wordW := 0
	pendingSpace := false

	flushLine := func() {
		lines = append(lines, renderAtoms(line))
		line, lineW = nil, 0
	}
	placeWord := func() {
		if len(word) == 0 {
			return
		}
		gap := 0
		if pendingSpace && lineW > 0 {
			gap = 1
		}
		if lineW > 0 && lineW+gap+wordW > width {
			flushLine()
			gap = 0
		}
		if gap == 1 {
			line = append(line, atom{text: " ", width: 1})
			lineW++
		}
		for _, a := range word {
			for a.width > 0 && lineW+a.width > width {
				head, tail := splitAtWidth(a.text, width-lineW)
				if head == "" && lineW == 0 {
					head, tail = splitAtWidth(a.text, 1)
				}
				if head != "" {
					line = append(line, atom{text: head, style: a.style, width: ansi.StringWidth(head)})
				}
				flushLine()
				a = atom{text: tail, style: a.style, width: ansi.StringWidth(tail)}
			}
			if a.width > 0 {
				line = append(line, a)
				lineW += a.width
			}
		}
		word, wordW, pendingSpace = nil, 0, false
	}

	for _, s := range spans {
		if s.text == hardBreak {
			placeWord()
			flushLine()
			pendingSpace = false
			continue
		}
		start := 0
		runes := []rune(s.text)
		for i := 0; i <= len(runes); i++ {
			if i < len(runes) && !unicode.IsSpace(runes[i]) {
				continue
			}
			if i > start {
				piece := string(runes[start:i])
				w := ansi.StringWidth(piece)
				word = append(word, atom{text: piece, style: s.style, width: w})
				wordW += w
			}
			if i < len(runes) {
				placeWord()
				pendingSpace = true
			}
			start = i + 1
		}
	}
	placeWord()
	if len(line) > 0 || len(lines) == 0 {
		flushLine()
	}
	return lines
}

// renderAtoms styles a line in runs: consecutive atoms sharing a style
// (spaces join the surrounding run) emit one SGR pair, not one per word.
func renderAtoms(atoms []atom) string {
	var b strings.Builder
	var run strings.Builder
	var runStyle lipgloss.Style
	runKey, pendingGap := "", ""
	flush := func() {
		if run.Len() > 0 {
			b.WriteString(runStyle.Render(run.String()))
			run.Reset()
		}
	}
	for _, a := range atoms {
		if strings.TrimSpace(a.text) == "" {
			pendingGap += a.text
			continue
		}
		key := a.style.Render("\x00")
		if key != runKey {
			flush()
			b.WriteString(pendingGap)
			runStyle, runKey = a.style, key
		} else {
			run.WriteString(pendingGap)
		}
		pendingGap = ""
		run.WriteString(a.text)
	}
	flush()
	return b.String()
}

// splitAtWidth cuts s so the head occupies at most w cells.
func splitAtWidth(s string, w int) (string, string) {
	if w <= 0 {
		return "", s
	}
	used := 0
	for i, r := range s {
		rw := ansi.StringWidth(string(r))
		if used+rw > w {
			return s[:i], s[i:]
		}
		used += rw
	}
	return s, ""
}

// renderStreamingMarkdown renders an in-flight reply: completed lines go
// through renderMarkdown, the unfinished last line stays raw so half-typed
// markup (an open ** or `) never flashes styled.
func renderStreamingMarkdown(text string, width int) string {
	idx := strings.LastIndexByte(text, '\n')
	if idx < 0 {
		return renderStyledText(assistantStyle, fitWidth(text, width))
	}
	done := renderMarkdown(text[:idx], width)
	tail := text[idx+1:]
	if tail == "" {
		return done
	}
	return done + "\n" + renderStyledText(assistantStyle, fitWidth(tail, width))
}
