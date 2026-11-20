package repo

import (
	"fmt"
	"testing"
	"time"

	"be/internal/clock"
	"be/internal/db"
	"be/internal/model"
)

func seedWindowProject(t *testing.T, pool *db.Pool, projectID string, workflows ...string) {
	t.Helper()
	if _, err := pool.Exec(`INSERT INTO projects (id, name, root_path, created_at, updated_at) VALUES (?, ?, '/tmp', datetime('now'), datetime('now'))`, projectID, projectID); err != nil {
		t.Fatalf("project: %v", err)
	}
	for _, wf := range workflows {
		if _, err := pool.Exec(`INSERT INTO workflows (id, project_id, description, scope_type, created_at, updated_at) VALUES (?, ?, '', 'project', datetime('now'), datetime('now'))`, wf, projectID); err != nil {
			t.Fatalf("workflow %s: %v", wf, err)
		}
	}
}

func insertWindowWFI(t *testing.T, pool *db.Pool, id, projectID, workflowID, status, scope string, createdAt time.Time) {
	t.Helper()
	ts := createdAt.UTC().Format(time.RFC3339Nano)
	if _, err := pool.Exec(`INSERT INTO workflow_instances (id, project_id, ticket_id, workflow_id, status, scope_type, created_at, updated_at)
		VALUES (?, ?, '', ?, ?, ?, ?, ?)`, id, projectID, workflowID, status, scope, ts, ts); err != nil {
		t.Fatalf("insert wfi %s: %v", id, err)
	}
}

func wfiIDs(list []*model.WorkflowInstance) []string {
	out := make([]string, len(list))
	for i, wi := range list {
		out[i] = wi.ID
	}
	return out
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func TestWorkflowInstanceWindow_NonTerminalAndVisibility(t *testing.T) {
	t.Parallel()
	pool := newTestPool(t)
	seedWindowProject(t, pool, "p1", "wf", "_delegate_host")
	seedWindowProject(t, pool, "p2", "wf")
	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	insertWindowWFI(t, pool, "a-active", "p1", "wf", "active", "project", base)
	insertWindowWFI(t, pool, "b-waiting", "p1", "wf", "waiting", "project", base.Add(time.Minute))
	insertWindowWFI(t, pool, "c-done", "p1", "wf", "completed", "project", base.Add(2*time.Minute))
	insertWindowWFI(t, pool, "d-failed", "p1", "wf", "failed", "project", base.Add(3*time.Minute))
	insertWindowWFI(t, pool, "e-pc", "p1", "wf", "project_completed", "project", base.Add(4*time.Minute))
	insertWindowWFI(t, pool, "f-hidden", "p1", "_delegate_host", "active", "project", base.Add(5*time.Minute))
	insertWindowWFI(t, pool, "g-ticket", "p1", "wf", "active", "ticket", base.Add(6*time.Minute))
	insertWindowWFI(t, pool, "h-other", "p2", "wf", "active", "project", base.Add(7*time.Minute))

	r := NewWorkflowInstanceRepo(pool, clock.Real())
	got, err := r.ListNonTerminalByProjectScope("P1") // case-insensitive
	if err != nil {
		t.Fatalf("ListNonTerminalByProjectScope: %v", err)
	}
	if want := []string{"b-waiting", "a-active"}; !equalStrings(wfiIDs(got), want) {
		t.Errorf("non-terminal = %v, want %v", wfiIDs(got), want)
	}

	term, err := r.ListTerminalByProjectScopeBefore("p1", nil, 10)
	if err != nil {
		t.Fatalf("ListTerminalByProjectScopeBefore: %v", err)
	}
	if want := []string{"e-pc", "d-failed", "c-done"}; !equalStrings(wfiIDs(term), want) {
		t.Errorf("terminal = %v, want %v", wfiIDs(term), want)
	}

	names, err := r.ListVisibleWorkflowNamesByProjectScope("p1")
	if err != nil {
		t.Fatalf("names: %v", err)
	}
	if want := []string{"wf"}; !equalStrings(names, want) {
		t.Errorf("names = %v, want %v", names, want)
	}
}

func TestWorkflowInstanceWindow_HiddenFilteredBeforeLimit(t *testing.T) {
	t.Parallel()
	pool := newTestPool(t)
	seedWindowProject(t, pool, "p1", "wf", "_delegate_host")
	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	insertWindowWFI(t, pool, "visible", "p1", "wf", "completed", "project", base)
	for i := 0; i < 5; i++ {
		insertWindowWFI(t, pool, fmt.Sprintf("hid-%d", i), "p1", "_delegate_host", "completed", "project", base.Add(time.Duration(i+1)*time.Minute))
	}
	r := NewWorkflowInstanceRepo(pool, clock.Real())
	got, err := r.ListTerminalByProjectScopeBefore("p1", nil, 2)
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if want := []string{"visible"}; !equalStrings(wfiIDs(got), want) {
		t.Errorf("terminal = %v, want %v", wfiIDs(got), want)
	}
}

func TestWorkflowInstanceWindow_CursorTieBreakPaging(t *testing.T) {
	t.Parallel()
	pool := newTestPool(t)
	seedWindowProject(t, pool, "p1", "wf")
	same := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	// 4 rows share created_at; 2 are strictly older/newer.
	insertWindowWFI(t, pool, "new", "p1", "wf", "completed", "project", same.Add(time.Hour))
	for _, id := range []string{"t1", "t2", "t3", "t4"} {
		insertWindowWFI(t, pool, id, "p1", "wf", "failed", "project", same)
	}
	insertWindowWFI(t, pool, "old", "p1", "wf", "completed", "project", same.Add(-time.Hour))

	r := NewWorkflowInstanceRepo(pool, clock.Real())
	var seen []string
	var cursor *model.WorkflowInstance
	for page := 0; page < 10; page++ {
		got, err := r.ListTerminalByProjectScopeBefore("p1", cursor, 2)
		if err != nil {
			t.Fatalf("page %d: %v", page, err)
		}
		if len(got) == 0 {
			break
		}
		seen = append(seen, wfiIDs(got)...)
		cursor = got[len(got)-1]
	}
	want := []string{"new", "t4", "t3", "t2", "t1", "old"}
	if !equalStrings(seen, want) {
		t.Errorf("paged ids = %v, want %v (no overlap/skip)", seen, want)
	}
}
