package consoleui

import (
	"charm.land/lipgloss/v2"
	"github.com/yuin/goldmark/ast"
	east "github.com/yuin/goldmark/extension/ast"
)

var (
	mdCodeSpanStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("116"))
	mdLinkColor     = lipgloss.Color("75")
)

// inlineSpans flattens a block's inline children into styled spans, carrying
// the accumulated style down to each text leaf.
func inlineSpans(n ast.Node, src []byte, style lipgloss.Style) []span {
	var out []span
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		out = append(out, inlineNode(c, src, style)...)
	}
	return out
}

func inlineNode(n ast.Node, src []byte, style lipgloss.Style) []span {
	switch v := n.(type) {
	case *ast.Text:
		out := []span{{text: string(v.Value(src)), style: style}}
		switch {
		case v.HardLineBreak():
			out = append(out, span{text: hardBreak})
		case v.SoftLineBreak():
			out = append(out, span{text: " ", style: style})
		}
		return out
	case *ast.String:
		return []span{{text: string(v.Value), style: style}}
	case *ast.CodeSpan:
		return []span{{text: codeSpanText(v, src), style: mdCodeSpanStyle}}
	case *ast.Emphasis:
		if v.Level >= 2 {
			return inlineSpans(v, src, style.Bold(true))
		}
		return inlineSpans(v, src, style.Italic(true))
	case *east.Strikethrough:
		return inlineSpans(v, src, style.Strikethrough(true))
	case *ast.Link:
		label := inlineSpans(v, src, style.Foreground(mdLinkColor).Underline(true))
		if url := string(v.Destination); url != "" && url != spansPlain(label) {
			label = append(label, span{text: " (" + url + ")", style: mutedStyle})
		}
		return label
	case *ast.AutoLink:
		return []span{{text: string(v.URL(src)), style: style.Foreground(mdLinkColor).Underline(true)}}
	case *ast.Image:
		return []span{{text: "[image: " + spansPlain(inlineSpans(v, src, style)) + "]", style: mutedStyle}}
	case *ast.RawHTML:
		var raw []byte
		for i := 0; i < v.Segments.Len(); i++ {
			seg := v.Segments.At(i)
			raw = append(raw, seg.Value(src)...)
		}
		return []span{{text: string(raw), style: style}}
	default:
		return inlineSpans(n, src, style)
	}
}

// codeSpanText concatenates a code span's raw text segments verbatim.
func codeSpanText(n *ast.CodeSpan, src []byte) string {
	var b []byte
	for c := n.FirstChild(); c != nil; c = c.NextSibling() {
		if t, ok := c.(*ast.Text); ok {
			b = append(b, t.Value(src)...)
		}
	}
	return string(b)
}

func spansPlain(spans []span) string {
	var b []byte
	for _, s := range spans {
		b = append(b, s.text...)
	}
	return string(b)
}
