package service

import (
	"encoding/json"
	"testing"

	"be/internal/clock"
	"be/internal/model"
	"be/internal/repo"
)

func TestBuildInstanceFindings_FiltersInternalKeys(t *testing.T) {
	t.Parallel()
	pool, svc, wfiID := setupDeriveTestEnv(t)
	insertSession(t, pool, "s1", wfiID, "analyzer", "completed", "pass", "")
	upsertSessionFindingsFromJSON(t, pool, wfiID, "s1", "analyzer", `{"k":"v"}`)

	fr := repo.NewFindingRepo(pool, clock.Real())
	for k, v := range map[string]string{"visible": `"yes"`, "_orchestration": `{"x":1}`, "obj": `{"a":2}`} {
		if err := fr.Upsert("workflow_instance", wfiID, k, json.RawMessage(v),
			repo.Denorm{WorkflowInstanceID: wfiID}, repo.Actor{Source: "system"}); err != nil {
			t.Fatalf("upsert %s: %v", k, err)
		}
	}

	f := svc.BuildInstanceFindings(&model.WorkflowInstance{ID: wfiID})
	if m, ok := f.Findings["analyzer"].(map[string]interface{}); !ok || m["k"] != "v" {
		t.Errorf("Findings[analyzer] = %v", f.Findings["analyzer"])
	}
	if f.WorkflowFindings["visible"] != "yes" {
		t.Errorf("WorkflowFindings[visible] = %v", f.WorkflowFindings["visible"])
	}
	if _, ok := f.WorkflowFindings["obj"].(map[string]interface{}); !ok {
		t.Errorf("WorkflowFindings[obj] = %T, want object", f.WorkflowFindings["obj"])
	}
	if _, ok := f.WorkflowFindings["_orchestration"]; ok {
		t.Errorf("_orchestration must be filtered")
	}
}

func TestBuildInstanceFindings_NoWorkflowFindingsIsNil(t *testing.T) {
	t.Parallel()
	_, svc, wfiID := setupDeriveTestEnv(t)
	f := svc.BuildInstanceFindings(&model.WorkflowInstance{ID: wfiID})
	if f.WorkflowFindings != nil {
		t.Errorf("WorkflowFindings = %v, want nil", f.WorkflowFindings)
	}
}

func TestFilterWorkflowFindings_OnlyInternalKeys(t *testing.T) {
	t.Parallel()
	got := filterWorkflowFindings(map[string]json.RawMessage{"_a": json.RawMessage(`1`)})
	if got != nil {
		t.Errorf("got %v, want nil", got)
	}
}
