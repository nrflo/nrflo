package service

import (
	"testing"
	"time"
)

// Two instances of the same workflow with different materialized layer
// policies must each report only their own policies, and the shared cache
// map must not be mutated by the merge.
func TestBuildV4StateSummary_MaterializedPoliciesNotLeakedAcrossInstances(t *testing.T) {
	t.Parallel()
	pool, svc := newWindowSvc(t)
	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	insertWindowInstance(t, pool, "i1", "wp", "wf-a", "active", base)
	insertWindowInstance(t, pool, "i2", "wp", "wf-a", "active", base.Add(time.Minute))
	insertWindowInstance(t, pool, "i3", "wp", "wf-a", "active", base.Add(2*time.Minute))
	for _, q := range []string{
		`INSERT INTO workflow_instance_layer_policies (instance_id, layer, pass_policy) VALUES ('i1', 1, 'all')`,
		`INSERT INTO workflow_instance_layer_policies (instance_id, layer, pass_policy) VALUES ('i2', 2, 'quorum:2')`,
	} {
		if _, err := pool.Exec(q); err != nil {
			t.Fatalf("seed policy: %v", err)
		}
	}
	if _, err := pool.Exec(`INSERT INTO workflow_layer_policies (project_id, workflow_id, layer, pass_policy, created_at, updated_at) VALUES ('wp', 'wf-a', 0, 'any', datetime('now'), datetime('now'))`); err != nil {
		t.Fatalf("seed def-level policy: %v", err)
	}

	res, err := svc.ListProjectWorkflowStates("wp", ProjectWorkflowWindowQuery{})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	want := map[string]map[int]string{
		"i1": {0: "any", 1: "all"},
		"i2": {0: "any", 2: "quorum:2"},
		"i3": {0: "any"},
	}
	for id, w := range want {
		got, _ := res.States[id]["layer_policies"].(map[int]string)
		if len(got) != len(w) {
			t.Errorf("%s layer_policies = %v, want %v", id, got, w)
			continue
		}
		for l, p := range w {
			if got[l] != p {
				t.Errorf("%s layer_policies[%d] = %q, want %q", id, l, got[l], p)
			}
		}
	}
}
