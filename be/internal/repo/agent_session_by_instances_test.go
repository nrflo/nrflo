package repo

import (
	"testing"
	"time"

	"be/internal/clock"
)

func TestAgentSessionRepo_GetByWorkflowInstanceIDs(t *testing.T) {
	t.Parallel()
	pool := newTestPool(t)
	seedWindowProject(t, pool, "p1", "wf")
	seedWindowProject(t, pool, "p2", "wf")
	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	for _, id := range []string{"w1", "w2", "w3"} {
		insertWindowWFI(t, pool, id, "p1", "wf", "active", "project", base)
	}
	insertWindowWFI(t, pool, "wx", "p2", "wf", "active", "project", base)

	ins := func(id, proj, wfi, phase, ticket, kind string, off int) {
		t.Helper()
		ts := base.Add(time.Duration(off) * time.Minute).Format(time.RFC3339Nano)
		if _, err := pool.Exec(`INSERT INTO agent_sessions (id, project_id, ticket_id, workflow_instance_id, phase, agent_type, status, kind, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 'ag', 'completed', ?, ?, ?)`, id, proj, ticket, wfi, phase, kind, ts, ts); err != nil {
			t.Fatalf("session %s: %v", id, err)
		}
	}
	ins("s1", "p1", "w1", "a", "", "workflow_agent", 1)
	ins("s2", "p1", "w2", "b", "", "workflow_agent", 2)
	ins("s3", "p1", "w3", "a", "", "workflow_agent", 3)
	ins("sx", "p2", "wx", "a", "", "workflow_agent", 4)
	ins("sobs", "p1", "w1", "a", "", "observer", 5)

	r := NewAgentSessionRepo(pool, clock.Real())

	got, err := r.GetByWorkflowInstanceIDs("P1", []string{"w1", "w2", "wx"}, "")
	if err != nil {
		t.Fatalf("GetByWorkflowInstanceIDs: %v", err)
	}
	var ids []string
	for _, s := range got {
		ids = append(ids, s.ID)
	}
	if want := []string{"s2", "s1"}; !equalStrings(ids, want) {
		t.Errorf("ids = %v, want %v (newest first, own project, workflow_agent only)", ids, want)
	}

	got, err = r.GetByWorkflowInstanceIDs("p1", []string{"w1", "w2", "w3"}, "a")
	if err != nil {
		t.Fatalf("phase filter: %v", err)
	}
	ids = nil
	for _, s := range got {
		ids = append(ids, s.ID)
	}
	if want := []string{"s3", "s1"}; !equalStrings(ids, want) {
		t.Errorf("phase ids = %v, want %v", ids, want)
	}

	got, err = r.GetByWorkflowInstanceIDs("p1", nil, "")
	if err != nil || got == nil || len(got) != 0 {
		t.Errorf("empty ids = %v, %v; want empty non-nil slice", got, err)
	}
}
