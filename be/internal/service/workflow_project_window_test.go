package service

import (
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"be/internal/clock"
	"be/internal/db"
)

func newWindowSvc(t *testing.T) (*db.Pool, *WorkflowService) {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "window.db")
	if err := svcCopyTemplateDB(dbPath); err != nil {
		t.Fatalf("copy template DB: %v", err)
	}
	pool, err := db.OpenPoolExisting(dbPath, db.DefaultPoolConfig())
	if err != nil {
		t.Fatalf("open pool: %v", err)
	}
	t.Cleanup(func() { pool.Close() })
	for _, p := range []string{"wp", "wp-other"} {
		if _, err := pool.Exec(`INSERT INTO projects (id, name, root_path, created_at, updated_at) VALUES (?, ?, '/tmp', datetime('now'), datetime('now'))`, p, p); err != nil {
			t.Fatalf("project: %v", err)
		}
		for _, wf := range []string{"wf-a", "wf-b", "_delegate_host"} {
			if _, err := pool.Exec(`INSERT INTO workflows (id, project_id, description, scope_type, created_at, updated_at) VALUES (?, ?, '', 'project', datetime('now'), datetime('now'))`, wf, p); err != nil {
				t.Fatalf("workflow: %v", err)
			}
		}
	}
	return pool, NewWorkflowService(pool, clock.Real())
}

func insertWindowInstance(t *testing.T, pool *db.Pool, id, project, wf, status string, created time.Time) {
	t.Helper()
	ts := created.UTC().Format(time.RFC3339Nano)
	if _, err := pool.Exec(`INSERT INTO workflow_instances (id, project_id, ticket_id, workflow_id, status, scope_type, created_at, updated_at)
		VALUES (?, ?, '', ?, ?, 'project', ?, ?)`, id, project, wf, status, ts, ts); err != nil {
		t.Fatalf("insert %s: %v", id, err)
	}
}

// seedWindow: 25 terminal (t00 oldest .. t24 newest) + 2 active/waiting.
func seedWindow(t *testing.T, pool *db.Pool) time.Time {
	t.Helper()
	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	statuses := []string{"completed", "failed", "project_completed"}
	for i := 0; i < 25; i++ {
		insertWindowInstance(t, pool, fmt.Sprintf("t%02d", i), "wp", "wf-a", statuses[i%3], base.Add(time.Duration(i)*time.Minute))
	}
	insertWindowInstance(t, pool, "act-old", "wp", "wf-a", "active", base.Add(-time.Hour))
	insertWindowInstance(t, pool, "wait-new", "wp", "wf-b", "waiting", base.Add(time.Hour))
	return base
}

func windowIDs(w *ProjectWorkflowWindow) map[string]bool {
	m := map[string]bool{}
	for _, wi := range w.Instances {
		m[wi.ID] = true
	}
	return m
}

func TestResolveProjectWorkflowWindow_Default(t *testing.T) {
	t.Parallel()
	pool, svc := newWindowSvc(t)
	seedWindow(t, pool)

	w, err := svc.ResolveProjectWorkflowWindow("wp", ProjectWorkflowWindowQuery{})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if len(w.Instances) != 22 {
		t.Fatalf("instances = %d, want 22 (20 terminal + 2 active)", len(w.Instances))
	}
	if !w.HasMore || w.NextBefore != "t05" {
		t.Errorf("HasMore=%v NextBefore=%q, want true/t05", w.HasMore, w.NextBefore)
	}
	ids := windowIDs(w)
	for i := 0; i < 5; i++ {
		if ids[fmt.Sprintf("t%02d", i)] {
			t.Errorf("oldest terminal t%02d must be absent", i)
		}
	}
	if !ids["act-old"] || !ids["wait-new"] {
		t.Errorf("non-terminal instances missing: %v", ids)
	}
	if w.Instances[0].ID != "wait-new" {
		t.Errorf("first = %s, want newest wait-new", w.Instances[0].ID)
	}
	if len(w.Names) != 2 {
		t.Errorf("names = %v, want wf-a, wf-b", w.Names)
	}
}

func TestResolveProjectWorkflowWindow_CursorPage(t *testing.T) {
	t.Parallel()
	pool, svc := newWindowSvc(t)
	seedWindow(t, pool)

	w, err := svc.ResolveProjectWorkflowWindow("wp", ProjectWorkflowWindowQuery{Before: "t05"})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if len(w.Instances) != 5 || w.HasMore || w.NextBefore != "" {
		t.Fatalf("got %d instances HasMore=%v next=%q, want 5/false/empty", len(w.Instances), w.HasMore, w.NextBefore)
	}
	for _, wi := range w.Instances {
		if wi.ID == "act-old" || wi.ID == "wait-new" {
			t.Errorf("cursor page must not include non-terminal %s", wi.ID)
		}
	}
}

func TestResolveProjectWorkflowWindow_InvalidCursor(t *testing.T) {
	t.Parallel()
	pool, svc := newWindowSvc(t)
	seedWindow(t, pool)
	insertWindowInstance(t, pool, "foreign", "wp-other", "wf-a", "completed", time.Now())
	insertWindowInstance(t, pool, "hidden", "wp", "_delegate_host", "completed", time.Now())

	for _, c := range []string{"nope", "foreign", "hidden"} {
		_, err := svc.ResolveProjectWorkflowWindow("wp", ProjectWorkflowWindowQuery{Before: c})
		if !errors.Is(err, ErrInvalidCursor) {
			t.Errorf("before=%q err = %v, want ErrInvalidCursor", c, err)
		}
	}
}

func TestResolveProjectWorkflowWindow_Limit(t *testing.T) {
	t.Parallel()
	pool, svc := newWindowSvc(t)
	seedWindow(t, pool)
	for _, tc := range []struct{ limit, wantTerminal int }{{5, 5}, {0, 20}, {-3, 20}, {500, 25}} {
		w, err := svc.ResolveProjectWorkflowWindow("wp", ProjectWorkflowWindowQuery{Limit: tc.limit})
		if err != nil {
			t.Fatalf("limit %d: %v", tc.limit, err)
		}
		if got := len(w.Instances) - 2; got != tc.wantTerminal {
			t.Errorf("limit %d terminal = %d, want %d", tc.limit, got, tc.wantTerminal)
		}
	}
	if MaxProjectWorkflowLimit != 100 {
		t.Errorf("MaxProjectWorkflowLimit = %d, want 100", MaxProjectWorkflowLimit)
	}
}

func TestResolveProjectWorkflowWindow_PinnedInstance(t *testing.T) {
	t.Parallel()
	pool, svc := newWindowSvc(t)
	seedWindow(t, pool)
	w, err := svc.ResolveProjectWorkflowWindow("wp", ProjectWorkflowWindowQuery{InstanceID: "t00"})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if !windowIDs(w)["t00"] || len(w.Instances) != 23 {
		t.Errorf("pinned t00 missing or wrong size %d", len(w.Instances))
	}
	// Unknown pin is ignored.
	w, err = svc.ResolveProjectWorkflowWindow("wp", ProjectWorkflowWindowQuery{InstanceID: "ghost"})
	if err != nil || len(w.Instances) != 22 {
		t.Errorf("unknown pin: err=%v n=%d, want nil/22", err, len(w.Instances))
	}
}

func TestResolveProjectWorkflowWindow_HiddenDoNotDisplace(t *testing.T) {
	t.Parallel()
	pool, svc := newWindowSvc(t)
	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	// wf-b only in old history, beyond the window.
	insertWindowInstance(t, pool, "old-b", "wp", "wf-b", "completed", base.Add(-24*time.Hour))
	for i := 0; i < 20; i++ {
		insertWindowInstance(t, pool, fmt.Sprintf("v%02d", i), "wp", "wf-a", "completed", base.Add(time.Duration(i)*time.Minute))
	}
	for i := 0; i < 30; i++ {
		insertWindowInstance(t, pool, fmt.Sprintf("h%02d", i), "wp", "_delegate_host", "completed", base.Add(time.Duration(100+i)*time.Minute))
	}
	w, err := svc.ResolveProjectWorkflowWindow("wp", ProjectWorkflowWindowQuery{})
	if err != nil {
		t.Fatalf("resolve: %v", err)
	}
	if len(w.Instances) != 20 {
		t.Errorf("instances = %d, want 20 visible", len(w.Instances))
	}
	for _, wi := range w.Instances {
		if wi.WorkflowID == "_delegate_host" {
			t.Errorf("hidden instance %s in window", wi.ID)
		}
	}
	if !w.HasMore || w.NextBefore != "v00" {
		t.Errorf("HasMore=%v next=%q, want true/v00", w.HasMore, w.NextBefore)
	}
	if len(w.Names) != 2 || w.Names[0] != "wf-a" || w.Names[1] != "wf-b" {
		t.Errorf("names = %v, want [wf-a wf-b]", w.Names)
	}
}

func TestGetVisibleProjectInstance(t *testing.T) {
	t.Parallel()
	pool, svc := newWindowSvc(t)
	now := time.Now()
	insertWindowInstance(t, pool, "ok", "wp", "wf-a", "completed", now)
	insertWindowInstance(t, pool, "foreign", "wp-other", "wf-a", "completed", now)
	insertWindowInstance(t, pool, "hidden", "wp", "_delegate_host", "completed", now)
	if _, err := pool.Exec(`INSERT INTO workflow_instances (id, project_id, ticket_id, workflow_id, status, scope_type, created_at, updated_at)
		VALUES ('tkt', 'wp', '', 'wf-a', 'active', 'ticket', datetime('now'), datetime('now'))`); err != nil {
		t.Fatalf("insert ticket-scope: %v", err)
	}
	if wi, err := svc.GetVisibleProjectInstance("WP", "ok"); err != nil || wi.ID != "ok" {
		t.Errorf("ok: %v %v", wi, err)
	}
	for _, id := range []string{"foreign", "hidden", "tkt", "missing"} {
		if _, err := svc.GetVisibleProjectInstance("wp", id); !errors.Is(err, ErrInstanceNotInProject) {
			t.Errorf("%s err = %v, want ErrInstanceNotInProject", id, err)
		}
	}
}

func TestListProjectWorkflowStates_SummaryHasNoFindings(t *testing.T) {
	t.Parallel()
	pool, svc := newWindowSvc(t)
	seedWindow(t, pool)
	res, err := svc.ListProjectWorkflowStates("wp", ProjectWorkflowWindowQuery{Limit: 3})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if len(res.States) != len(res.Instances) || len(res.States) != 5 {
		t.Fatalf("states = %d instances = %d, want 5", len(res.States), len(res.Instances))
	}
	for id, st := range res.States {
		assertKeysAbsent(t, st, "findings", "workflow_findings")
		if st["instance_id"] != id {
			t.Errorf("state[%s].instance_id = %v", id, st["instance_id"])
		}
	}
}
