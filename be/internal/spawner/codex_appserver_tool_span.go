package spawner

import (
	"encoding/json"
	"time"

	"be/internal/repo"
)

// Codex tool spans: item/started persists the invoke row keyed by the
// app-server item id (tool_use_id), so a running tool is visible while it
// runs; item/completed closes that span and persists the result as its own
// row. A completed item with no open start row (e.g. a resume that skipped
// item/started) falls back to one combined invoke row.

func (ss *spawnerSink) MarkToolEnded(sessionID, toolUseID string) bool {
	pool := ss.s.pool()
	if pool == nil || toolUseID == "" {
		return false
	}
	now := ss.s.config.Clock.Now().UTC().Format(time.RFC3339Nano)
	ok, _ := repo.NewAgentMessageRepo(pool, ss.s.config.Clock).SetToolEnded(sessionID, toolUseID, now)
	return ok
}

// codexToolInvoke is the persisted invoke row for a tool-shaped item.
type codexToolInvoke struct {
	content  string
	category string
	input    []byte
}

// codexInvokeFor maps a tool-shaped item to its invoke row; ok=false for
// non-tool items.
func codexInvokeFor(it appServerItem) (codexToolInvoke, bool) {
	switch it.Type {
	case "commandExecution":
		input, _ := json.Marshal(map[string]string{"command": it.Command})
		return codexToolInvoke{content: "[Bash] " + it.Command, category: "tool", input: input}, true
	case "mcpToolCall":
		name := "mcp__" + it.Server + "__" + it.Tool
		var args map[string]interface{}
		if len(it.Arguments) > 0 {
			_ = json.Unmarshal(it.Arguments, &args)
		}
		return codexToolInvoke{content: FormatToolDetail(name, args), category: ToolCategory(name), input: it.Arguments}, true
	case "webSearch":
		input, _ := json.Marshal(map[string]string{"query": it.Query})
		return codexToolInvoke{content: FormatToolDetail("WebSearch", map[string]interface{}{"query": it.Query}), category: "tool", input: input}, true
	}
	return codexToolInvoke{}, false
}

// dispatchStartedItem persists the invoke row for a tool-shaped item the
// moment it starts; every other item only bumps the heartbeat.
func dispatchStartedItem(sessionID string, params json.RawMessage, sink Sink) {
	var p struct {
		Item appServerItem `json:"item"`
	}
	if json.Unmarshal(params, &p) != nil || p.Item.ID == "" {
		sink.BumpLastMessage(sessionID)
		return
	}
	inv, ok := codexInvokeFor(p.Item)
	if !ok {
		sink.BumpLastMessage(sessionID)
		return
	}
	emitMessageWithPayload(sessionID, inv.content, inv.category, BuildToolInvokePayload(p.Item.ID, inv.input), sink)
}

// closeCodexToolSpan closes the item's open invoke row; false means no start
// row was recorded and the caller must persist the invoke itself.
func closeCodexToolSpan(sessionID string, it appServerItem, sink Sink) bool {
	return it.ID != "" && sink.MarkToolEnded(sessionID, it.ID)
}
