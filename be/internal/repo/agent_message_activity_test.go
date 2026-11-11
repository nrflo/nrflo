package repo

import (
	"testing"

	"be/internal/clock"
)

func TestLastToolBySessionIDs_NewestSpanPerSession(t *testing.T) {
	pool := newTestPool(t)
	if _, err := pool.Exec(`INSERT INTO projects (id, name, created_at, updated_at) VALUES ('p', 'P', datetime('now'), datetime('now'))`); err != nil {
		t.Fatalf("seed project: %v", err)
	}
	for _, sid := range []string{"a", "b", "c"} {
		if _, err := pool.Exec(
			`INSERT INTO agent_sessions (id, project_id, ticket_id, phase, node_id, agent_type, status, kind, created_at, updated_at)
			 VALUES (?, 'p', '', 'ph', 'node', 'ag', 'running', 'workflow_agent', datetime('now'), datetime('now'))`, sid); err != nil {
			t.Fatalf("seed session: %v", err)
		}
	}
	r := NewAgentMessageRepo(pool, clock.Real())
	must := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	must(r.InsertBatch("a", []MessageEntry{
		{Content: "[Read] x", Category: "tool", Payload: `{"tool_use_id":"t1"}`},
		{Content: "[Bash] make test", Category: "tool", Payload: `{"tool_use_id":"t2"}`},
		{Content: "[Bash] → ok", Category: "tool"}, // result row: no tool_use_id
		{Content: "thinking", Category: "text"},
	}))
	_, err := r.SetToolEnded("a", "t1", "2026-01-01T00:00:00Z")
	must(err)
	must(r.InsertBatch("b", []MessageEntry{{Content: "[Grep] y", Category: "tool", Payload: `{"tool_use_id":"g1"}`}}))
	_, err = r.SetToolEnded("b", "g1", "2026-01-01T00:00:05Z")
	must(err)
	must(r.InsertBatch("c", []MessageEntry{{Content: "hello", Category: "text"}}))

	got, err := r.LastToolBySessionIDs([]string{"a", "b", "c", "missing"})
	must(err)
	if len(got) != 2 {
		t.Fatalf("want entries for a,b only, got %+v", got)
	}
	if a := got["a"]; a.Content != "[Bash] make test" || a.EndedAt != "" || a.StartedAt == "" {
		t.Errorf("a = %+v, want open [Bash] make test span", a)
	}
	if b := got["b"]; b.Content != "[Grep] y" || b.EndedAt != "2026-01-01T00:00:05Z" {
		t.Errorf("b = %+v, want closed [Grep] y span", b)
	}

	empty, err := r.LastToolBySessionIDs(nil)
	must(err)
	if len(empty) != 0 {
		t.Errorf("nil ids: %+v", empty)
	}
}
