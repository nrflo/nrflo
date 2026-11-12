package spawner

import (
	"encoding/json"
	"testing"
)

func TestClaudeEngine_BackgroundTaskTracking(t *testing.T) {
	e := &claudeEngine{}
	line := func(v any) json.RawMessage { b, _ := json.Marshal(v); return b }
	result := func(text string) json.RawMessage {
		return line([]map[string]any{{"type": "tool_result", "tool_use_id": "t", "content": text}})
	}

	e.trackBackgroundUserLine(result("Command running in background with ID: aaa1. Output is being written to: /x"))
	e.trackBackgroundUserLine(result("Command did not complete within its 5s timeout and was moved to the background (ID: bbb2). Output…"))
	e.trackBackgroundUserLine(result("Command running in background with ID: ccc3. Output…"))
	if n := len(e.bgTasks); n != 3 {
		t.Fatalf("after starts: %d tasks, want 3", n)
	}
	e.trackBackgroundUserLine(line("<task-notification>\n<task-id>aaa1</task-id>\n<status>completed</status>\n</task-notification>"))
	e.trackBackgroundUserLine(result(`{"message":"Successfully stopped task: ccc3 (./long.sh)","task_id":"ccc3"}`))
	if _, ok := e.bgTasks["bbb2"]; !ok || len(e.bgTasks) != 1 {
		t.Fatalf("remaining = %v, want only bbb2", e.bgTasks)
	}
}

func TestCodexEngine_BackgroundTaskTracking(t *testing.T) {
	e := newCodexEngine(&testSink{})
	env := func(method, id string) rpcEnvelope {
		return rpcEnvelope{Method: method, Params: json.RawMessage(`{"turnId":"t1","item":{"type":"commandExecution","id":"` + id + `"}}`)}
	}
	e.turnActive = true
	e.trackExecLocked(env("item/started", "fg"))
	e.trackExecLocked(env("item/started", "bg"))
	e.trackExecLocked(env("item/completed", "fg"))
	if n := e.BackgroundTasks(); n != 0 {
		t.Errorf("mid-turn = %d, want 0 (running items belong to the turn)", n)
	}
	e.turnActive = false
	if n := e.BackgroundTasks(); n != 1 {
		t.Errorf("idle = %d, want 1", n)
	}
	e.trackExecLocked(env("item/completed", "bg"))
	e.bgPending = []string{"queued callback"}
	if n := e.BackgroundTasks(); n != 1 {
		t.Errorf("pending callback = %d, want 1", n)
	}
}
