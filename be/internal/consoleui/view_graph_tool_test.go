package consoleui

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/charmbracelet/x/ansi"

	"be/internal/types"
)

func TestRenderFlowTree_RunningToolLine(t *testing.T) {
	t.Parallel()
	now, _ := time.Parse(time.RFC3339, "2026-08-10T10:03:00Z")
	flow := fixtureFlow()
	flow.Nodes[2].LastTool = &types.SessionFlowTool{Label: "[Bash] go test ./...", StartedAt: "2026-08-10T10:02:13Z"}
	lines := renderFlowTree(flow, 120, now)
	if len(lines) != 4 {
		t.Fatalf("want 4 lines (3 nodes + tool), got %d: %q", len(lines), lines)
	}
	last := ansi.Strip(lines[3])
	if !strings.Contains(last, "⚙ [Bash] go test ./...") || !strings.Contains(last, "47s") {
		t.Errorf("tool line = %q", last)
	}
	if !strings.HasPrefix(last, "    ") {
		t.Errorf("tool line of a last child must not draw a rail: %q", last)
	}
}

func TestFlowToolLine_Finished(t *testing.T) {
	t.Parallel()
	now, _ := time.Parse(time.RFC3339, "2026-08-10T10:03:00Z")
	got := ansi.Strip(flowToolLine(&types.SessionFlowTool{
		Label: "[Read] a.go", StartedAt: "2026-08-10T10:02:40Z", EndedAt: "2026-08-10T10:02:48Z",
	}, now))
	if got != "✓ [Read] a.go · 8s · done 12s ago" {
		t.Errorf("finished tool line = %q", got)
	}
	if flowToolLine(nil, now) != "" || flowToolLine(&types.SessionFlowTool{Label: "x", StartedAt: "bad"}, now) != "" {
		t.Error("nil/unparseable span must render nothing")
	}
}

func TestGraphActivityCmd_DebouncesGraphSessions(t *testing.T) {
	t.Parallel()
	m := &model{}
	m.graph.open, m.graph.haveFlow = true, true
	m.graph.flow = fixtureFlow()

	sid, _ := json.Marshal("worker-2")
	other := []Event{{Type: "messages.updated", Data: map[string]json.RawMessage{"session_id": json.RawMessage(`"elsewhere"`)}}}
	if m.graphActivityCmd(other) != nil {
		t.Fatal("event for a session outside the graph must not refetch")
	}
	hit := []Event{{Type: "messages.updated", Data: map[string]json.RawMessage{"session_id": sid}}}
	if m.graphActivityCmd(hit) == nil || !m.graph.refetchQueued {
		t.Fatal("event for a graph session must queue a refetch")
	}
	if m.graphActivityCmd(hit) != nil {
		t.Error("second event while queued must coalesce")
	}
	m.graph.open = false
	if m.handleGraphRefetch() != nil || m.graph.refetchQueued {
		t.Error("refetch after close must clear the queue and do nothing")
	}
}
