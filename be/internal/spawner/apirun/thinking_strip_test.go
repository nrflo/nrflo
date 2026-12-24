package apirun

import (
	"context"
	"testing"

	"be/internal/spawner/apirun/provider"
)

// thinkingMsgs builds n alternating messages whose assistant turns lead with a
// signed thinking block.
func thinkingMsgs(n int) []provider.Message {
	msgs := altMsgs(n)
	for i := range msgs {
		if msgs[i].Role == "assistant" {
			msgs[i].Content = append([]provider.ContentBlock{{Type: "thinking", Signature: "sig"}}, msgs[i].Content...)
		}
	}
	return msgs
}

func countThinking(msgs []provider.Message) int {
	n := 0
	for _, m := range msgs {
		for _, b := range m.Content {
			if b.Type == "thinking" || b.Type == "redacted_thinking" {
				n++
			}
		}
	}
	return n
}

func TestApplyCompactionPlan_StripsThinkingAfterDigestOnly(t *testing.T) {
	msgs := thinkingMsgs(11)
	prov := newRecordingProvider(endTurn("DIGEST", provider.Usage{}))
	cfg := Config{Provider: prov, Sink: &recordingSink{}}

	out := applyCompactionPlan(context.Background(), cfg, msgs, CompactionPlan{KeepPrefixMsgs: 2, KeepSuffixMsgs: 4})

	if got := countThinking(out[:2]); got != 1 {
		t.Errorf("prefix thinking blocks = %d, want 1 (its prefix is unchanged)", got)
	}
	if len(out) <= 3 {
		t.Fatalf("no suffix kept: %+v", out)
	}
	if got := countThinking(out[2:]); got != 0 {
		t.Errorf("thinking blocks after the digest = %d, want 0", got)
	}
	if got := countThinking(msgs); got != 5 {
		t.Errorf("input mutated: thinking blocks = %d, want 5", got)
	}
	assertNoAdjacentSameRole(t, out)
}

func TestSummarizeHistory_SendsNoThinking(t *testing.T) {
	prov := newRecordingProvider(endTurn("S", provider.Usage{}))
	if _, err := summarizeHistory(context.Background(), Config{Provider: prov}, thinkingMsgs(4)); err != nil {
		t.Fatalf("summarizeHistory: %v", err)
	}
	if got := countThinking(prov.requests[0].Messages); got != 0 {
		t.Errorf("summarize request carries %d thinking blocks, want 0", got)
	}
}

func TestStripThinking_ThinkingOnlyMessageStaysNonEmpty(t *testing.T) {
	out := stripThinking([]provider.Message{{Role: "assistant", Content: []provider.ContentBlock{{Type: "redacted_thinking", Data: "x"}}}})
	if len(out) != 1 || len(out[0].Content) != 1 || out[0].Content[0].Type != "text" || out[0].Content[0].Text == "" {
		t.Errorf("stripThinking = %+v, want one non-empty text block", out)
	}
}
