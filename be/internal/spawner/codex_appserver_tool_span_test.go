package spawner

import (
	"encoding/json"
	"strings"
	"testing"
)

func codexEnv(method, params string) rpcEnvelope {
	return rpcEnvelope{Method: method, Params: json.RawMessage(params)}
}

func TestCodexToolSpan_MCPStartedThenCompleted(t *testing.T) {
	sink := &testSink{}
	item := `{"id":"m1","type":"mcpToolCall","server":"nrflo","tool":"ticket_get","arguments":{"id":"T-1"}`
	dispatchAppServerEvent("s", codexEnv("item/started", `{"item":`+item+`}}`), sink, 0, nil)

	if len(sink.recordedMsgs) != 1 {
		t.Fatalf("started: want 1 invoke row, got %d", len(sink.recordedMsgs))
	}
	if !strings.Contains(sink.recordedMsgs[0].payload, `"tool_use_id":"m1"`) {
		t.Errorf("invoke row missing tool_use_id: %q", sink.recordedMsgs[0].payload)
	}

	dispatchAppServerEvent("s", codexEnv("item/completed",
		`{"item":`+item+`,"result":{"content":[{"type":"text","text":"ok"}]}}}`), sink, 0, nil)

	if len(sink.endedIDs) != 1 || sink.endedIDs[0] != "m1" {
		t.Errorf("span not closed: %v", sink.endedIDs)
	}
	if len(sink.recordedMsgs) != 2 || !strings.Contains(sink.recordedMsgs[1].content, "ok") {
		t.Errorf("completed: want only a result row appended, got %+v", sink.recordedMsgs)
	}
}

func TestCodexToolSpan_CompletedWithoutStartFallsBack(t *testing.T) {
	sink := &testSink{}
	dispatchAppServerEvent("s", codexEnv("item/completed",
		`{"item":{"id":"c9","type":"commandExecution","command":"ls","aggregatedOutput":"a","exitCode":0}}`), sink, 0, nil)

	if len(sink.recordedMsgs) != 1 {
		t.Fatalf("want 1 combined row, got %+v", sink.recordedMsgs)
	}
	got := sink.recordedMsgs[0].content
	if !strings.Contains(got, "[Bash] ls") || !strings.Contains(got, "exit 0") {
		t.Errorf("combined row = %q", got)
	}
}

func TestCodexToolSpan_NonToolStartedOnlyBumps(t *testing.T) {
	sink := &testSink{}
	dispatchAppServerEvent("s", codexEnv("item/started", `{"item":{"id":"r1","type":"reasoning"}}`), sink, 0, nil)
	if len(sink.recordedMsgs) != 0 || sink.bumpCount != 1 {
		t.Errorf("reasoning start: rows=%d bumps=%d", len(sink.recordedMsgs), sink.bumpCount)
	}
}
