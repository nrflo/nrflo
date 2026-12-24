package apirun

import "be/internal/spawner/apirun/provider"

// stripThinking returns msgs without thinking/redacted_thinking blocks.
// Anthropic signatures bind each block to the system prompt, tools and messages
// that preceded it, so replaying one behind an edited prefix is a 400 on
// Opus/Sonnet 5.6 and Fable 5.2. The input is never mutated.
func stripThinking(msgs []provider.Message) []provider.Message {
	out := make([]provider.Message, len(msgs))
	for i, m := range msgs {
		kept := make([]provider.ContentBlock, 0, len(m.Content))
		for _, b := range m.Content {
			if b.Type != "thinking" && b.Type != "redacted_thinking" {
				kept = append(kept, b)
			}
		}
		if len(kept) == 0 && len(m.Content) > 0 {
			// Dropping the message would break role alternation; empty content is rejected.
			kept = append(kept, provider.ContentBlock{Type: "text", Text: "(no visible output)"})
		}
		out[i] = provider.Message{Role: m.Role, Content: kept}
	}
	return out
}
