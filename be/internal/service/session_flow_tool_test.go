package service

import (
	"testing"

	"be/internal/clock"
	"be/internal/model"
	"be/internal/repo"
)

// TestBuildSessionFlow_LastToolOnRunningNodesOnly: a running worker carries
// its newest open tool span; a completed caller with tool rows gets none.
func TestBuildSessionFlow_LastToolOnRunningNodesOnly(t *testing.T) {
	t.Parallel()
	pool, _, wfiID := setupTraceTestEnv(t)
	insertTraceSession(t, pool, traceSession{id: "s-root", wfiID: wfiID, agentType: "caller", status: "completed", startedAt: "2025-01-01T00:00:00Z"})
	insertSubLaneSession(t, pool, subLaneSession{id: "s-w", wfiID: wfiID, phase: "_delegate", nodeID: "_delegate",
		agentType: "_t1_executor", status: "running", startedAt: "2025-01-01T00:01:00Z"})
	insertDelegation(t, pool, &model.Delegation{ID: "wfi-trace.d1", CallerSessionID: "s-root", WorkflowInstanceID: wfiID, ProjectID: "test-proj", Tier: "executor", Fanout: 1, Depth: 1}, 0, "s-w")

	msgs := repo.NewAgentMessageRepo(pool, clock.Real())
	if err := msgs.InsertBatch("s-root", []repo.MessageEntry{{Content: "[Read] a", Category: "tool", Payload: `{"tool_use_id":"r1"}`}}); err != nil {
		t.Fatal(err)
	}
	if err := msgs.InsertBatch("s-w", []repo.MessageEntry{{Content: "[Bash] go test ./...\nmore", Category: "tool", Payload: `{"tool_use_id":"b1"}`}}); err != nil {
		t.Fatal(err)
	}

	flow, err := BuildSessionFlow(pool, clock.Real(), "s-root")
	if err != nil {
		t.Fatalf("BuildSessionFlow: %v", err)
	}
	for _, n := range flow.Nodes {
		switch n.SessionID {
		case "s-root":
			if n.LastTool != nil {
				t.Errorf("completed root got LastTool %+v", n.LastTool)
			}
		case "s-w":
			if n.LastTool == nil || n.LastTool.Label != "[Bash] go test ./..." || n.LastTool.EndedAt != "" || n.LastTool.StartedAt == "" {
				t.Errorf("worker LastTool = %+v", n.LastTool)
			}
		}
	}
}
