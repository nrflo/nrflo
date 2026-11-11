package consoleui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

const mdSample = "Tests pass (`make test` took 54.6s).\n\n" +
	"**Server side**\n" +
	"- `repo/activity.go`: a new query fetches the newest tool call for every session.\n" +
	"- second *item*\n" +
	"  1. nested one\n" +
	"  2. nested two\n\n" +
	"## Heading\n\n" +
	"> quoted **text**\n\n" +
	"| a | bb |\n|---|---|\n| `x` | y |\n\n" +
	"```go\nfunc main() {\n\tprintln(\"hi\")\n}\n```\n\n" +
	"See [docs](https://example.com)."

func TestRenderMarkdown_Layout(t *testing.T) {
	t.Parallel()
	got := ansi.Strip(renderMarkdown(mdSample, 40))
	want := strings.Join([]string{
		"Tests pass (make test took 54.6s).",
		"",
		"Server side",
		"",
		"• repo/activity.go: a new query fetches",
		"  the newest tool call for every",
		"  session.",
		"• second item",
		"  1. nested one",
		"  2. nested two",
		"",
		"Heading",
		"",
		"│ quoted text",
		"",
		"a │ bb",
		"──────",
		"x │ y",
		"",
		"  func main() {",
		"      println(\"hi\")",
		"  }",
		"",
		"See docs (https://example.com).",
	}, "\n")
	if got != want {
		t.Errorf("layout mismatch\n got:\n%s\nwant:\n%s", got, want)
	}
}

func TestRenderMarkdown_WidthAndTabInvariant(t *testing.T) {
	t.Parallel()
	long := mdSample + "\n\n" + strings.Repeat("x", 90) + " `" + strings.Repeat("y", 70) + "`"
	for w := 1; w <= 50; w++ {
		for _, line := range strings.Split(renderMarkdown(long, w), "\n") {
			if ansi.StringWidth(line) > w {
				t.Fatalf("width %d: line over width: %q", w, ansi.Strip(line))
			}
			if strings.ContainsRune(line, '\t') {
				t.Fatalf("width %d: tab in line %q", w, line)
			}
		}
	}
}

func TestRenderMarkdown_InlineStyles(t *testing.T) {
	t.Parallel()
	out := renderMarkdown("plain `code` **bold** *it*", 80)
	for _, want := range []string{
		mdCodeSpanStyle.Render("code"),
		assistantStyle.Bold(true).Render("bold"),
		assistantStyle.Italic(true).Render("it"),
	} {
		if !strings.Contains(out, want) {
			t.Errorf("missing styled run %q in %q", want, out)
		}
	}
	if strings.Contains(ansi.Strip(out), "`") || strings.Contains(ansi.Strip(out), "*") {
		t.Errorf("markdown markers leaked: %q", ansi.Strip(out))
	}
}

func TestRenderStreamingMarkdown_TailStaysRaw(t *testing.T) {
	t.Parallel()
	got := ansi.Strip(renderStreamingMarkdown("done **line**\nhalf **bo", 80))
	if got != "done line\nhalf **bo" {
		t.Errorf("streaming = %q", got)
	}
	if ansi.Strip(renderStreamingMarkdown("no newline `x", 80)) != "no newline `x" {
		t.Error("single unfinished line must stay raw")
	}
}

func TestRenderMessageBody_AssistantUsesMarkdown(t *testing.T) {
	t.Parallel()
	got := ansi.Strip(renderMessageBody(Message{Category: "text", Content: "  **hi** `x`  "}, 80))
	if got != "hi x" {
		t.Errorf("assistant row = %q", got)
	}
	if renderMessageBody(Message{Category: "text", Content: "  \n "}, 80) != "" {
		t.Error("whitespace-only assistant row must render empty")
	}
	if user := ansi.Strip(renderMessageBody(Message{Category: "user_input", Content: "**raw**"}, 80)); user != "**raw**" {
		t.Errorf("user input must stay literal, got %q", user)
	}
}
