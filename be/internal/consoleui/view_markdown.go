package consoleui

import (
	"strconv"
	"strings"

	"github.com/alecthomas/chroma/v2/lexers"
	"github.com/charmbracelet/x/ansi"
	"github.com/yuin/goldmark"
	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/extension"
	east "github.com/yuin/goldmark/extension/ast"
	"github.com/yuin/goldmark/text"
)

var mdParser = goldmark.New(goldmark.WithExtensions(extension.Strikethrough, extension.Table, extension.Linkify)).Parser()

// renderMarkdown renders assistant prose as styled terminal lines: inline
// code/bold/italic/links, headings, lists, quotes, tables, and chroma-
// highlighted fences. Every line is width-bounded and tab-free, the
// invariant printed rows require.
func renderMarkdown(src string, width int) string {
	src = expandTabs(src)
	width = max(1, width)
	b := []byte(src)
	doc := mdParser.Parse(text.NewReader(b))
	lines := mdBlocks(doc, b, width)
	for i, l := range lines {
		if ansi.StringWidth(l) > width {
			lines[i] = ansi.Truncate(l, width, "")
		}
	}
	return strings.Join(lines, "\n")
}

// mdBlocks renders a container's block children, separated by one blank line
// (none between items of a tight list).
func mdBlocks(parent ast.Node, src []byte, width int) []string {
	var out []string
	for c := parent.FirstChild(); c != nil; c = c.NextSibling() {
		block := mdBlock(c, src, width)
		if len(block) == 0 {
			continue
		}
		if len(out) > 0 && !tightSibling(c) {
			out = append(out, "")
		}
		out = append(out, block...)
	}
	return out
}

// tightSibling: a tight list's items, and a paragraph directly inside one,
// pack without blank separators.
func tightSibling(n ast.Node) bool {
	if l, ok := n.Parent().(*ast.List); ok {
		return l.IsTight
	}
	if item, ok := n.Parent().(*ast.ListItem); ok {
		if l, ok := item.Parent().(*ast.List); ok {
			return l.IsTight
		}
	}
	return false
}

func mdBlock(n ast.Node, src []byte, width int) []string {
	switch v := n.(type) {
	case *ast.Paragraph, *ast.TextBlock:
		return wrapSpans(inlineSpans(v, src, assistantStyle), width)
	case *ast.Heading:
		style := assistantStyle.Bold(true)
		if v.Level == 1 {
			style = style.Underline(true)
		}
		return wrapSpans(inlineSpans(v, src, style), width)
	case *ast.FencedCodeBlock:
		return mdCode(blockText(v, src), string(v.Language(src)), width)
	case *ast.CodeBlock:
		return mdCode(blockText(v, src), "", width)
	case *ast.List:
		return mdList(v, src, width)
	case *ast.Blockquote:
		return prefixLines(mdBlocks(v, src, width-2), mutedStyle.Render("│ "), mutedStyle.Render("│ "))
	case *ast.ThematicBreak:
		return []string{mutedStyle.Render(strings.Repeat("─", min(width, 40)))}
	case *ast.HTMLBlock:
		return strings.Split(strings.TrimRight(blockText(v, src), "\n"), "\n")
	case *east.Table:
		return mdTable(v, src, width)
	default:
		return mdBlocks(n, src, width)
	}
}

// mdCode renders a fence indented two cells, highlighted by its language
// when chroma knows it, else in the inline-code color.
func mdCode(code, lang string, width int) []string {
	code = strings.TrimRight(code, "\n")
	lexer := lexers.Get(lang)
	var body string
	if lang == "" || lexer == nil {
		body = renderStyledText(mdCodeSpanStyle, code)
	} else {
		body = highlightWith(lexer, code, assistantStyle)
	}
	lines := strings.Split(body, "\n")
	for i, l := range lines {
		lines[i] = "  " + ansi.Truncate(l, max(1, width-2), "")
	}
	return lines
}

func mdList(l *ast.List, src []byte, width int) []string {
	var out []string
	num := l.Start
	for item := l.FirstChild(); item != nil; item = item.NextSibling() {
		marker := "• "
		if l.IsOrdered() {
			marker = strconv.Itoa(num) + ". "
			num++
		}
		pad := strings.Repeat(" ", ansi.StringWidth(marker))
		body := mdBlocks(item, src, width-len(pad))
		if len(body) == 0 {
			body = []string{""}
		}
		if len(out) > 0 && !l.IsTight {
			out = append(out, "")
		}
		out = append(out, prefixLines(body, mutedStyle.Render(marker), pad)...)
	}
	return out
}

func prefixLines(lines []string, first, rest string) []string {
	out := make([]string, len(lines))
	for i, l := range lines {
		p := rest
		if i == 0 {
			p = first
		}
		if l == "" && i > 0 {
			out[i] = ""
			continue
		}
		out[i] = p + l
	}
	return out
}

// blockText joins a block's raw source lines.
func blockText(n ast.Node, src []byte) string {
	var b strings.Builder
	lines := n.Lines()
	for i := 0; i < lines.Len(); i++ {
		seg := lines.At(i)
		b.Write(seg.Value(src))
	}
	return b.String()
}

// mdTable renders a GFM table as padded columns with a rule under the
// header; cells keep inline styling.
func mdTable(t *east.Table, src []byte, width int) []string {
	var rows [][][]span
	for r := t.FirstChild(); r != nil; r = r.NextSibling() {
		var cells [][]span
		for c := r.FirstChild(); c != nil; c = c.NextSibling() {
			style := assistantStyle
			if _, header := r.(*east.TableHeader); header {
				style = style.Bold(true)
			}
			cells = append(cells, inlineSpans(c, src, style))
		}
		rows = append(rows, cells)
	}
	var colW []int
	for _, row := range rows {
		for i, cell := range row {
			if i >= len(colW) {
				colW = append(colW, 0)
			}
			colW[i] = max(colW[i], ansi.StringWidth(spansPlain(cell)))
		}
	}
	var out []string
	for ri, row := range rows {
		var b strings.Builder
		for i, cell := range row {
			if i > 0 {
				b.WriteString(mutedStyle.Render(" │ "))
			}
			b.WriteString(renderSpansInline(cell))
			b.WriteString(strings.Repeat(" ", colW[i]-ansi.StringWidth(spansPlain(cell))))
		}
		out = append(out, strings.TrimRight(b.String(), " "))
		if ri == 0 {
			total := 0
			for _, w := range colW {
				total += w
			}
			out = append(out, mutedStyle.Render(strings.Repeat("─", min(width, total+3*max(0, len(colW)-1)))))
		}
	}
	return out
}

func renderSpansInline(spans []span) string {
	var b strings.Builder
	for _, s := range spans {
		if s.text == hardBreak {
			b.WriteString(" ")
			continue
		}
		b.WriteString(s.style.Render(s.text))
	}
	return b.String()
}
