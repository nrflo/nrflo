package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"be/internal/clock"
	"be/internal/repo"
)

func getInstanceFindings(t *testing.T, s *Server, iid string) (int, map[string]interface{}) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/workflow-instances/"+iid+"/findings", nil)
	req.SetPathValue("iid", iid)
	rr := httptest.NewRecorder()
	s.handleGetInstanceFindings(rr, req)
	var resp map[string]interface{}
	_ = json.NewDecoder(rr.Body).Decode(&resp)
	return rr.Code, resp
}

func TestHandleGetInstanceFindings(t *testing.T) {
	s, database := newActiveWorkflowsServer(t)
	defer database.Close()
	seedWindowProject(t, database)
	insertWindowSession(t, database, "s1", "act")

	fr := repo.NewFindingRepo(s.pool, clock.Real())
	den := repo.Denorm{ProjectID: "wp", WorkflowInstanceID: "act", AgentType: "ag"}
	act := repo.Actor{Source: "system"}
	for _, f := range []struct{ scope, id, k, v string }{
		{"session", "s1", "sk", `"sv"`},
		{"workflow_instance", "act", "wk", `"wv"`},
		{"workflow_instance", "act", "_internal", `"hidden"`},
	} {
		if err := fr.Upsert(f.scope, f.id, f.k, json.RawMessage(f.v), den, act); err != nil {
			t.Fatalf("upsert %s: %v", f.k, err)
		}
	}

	code, resp := getInstanceFindings(t, s, "act")
	if code != 200 {
		t.Fatalf("status = %d", code)
	}
	if resp["workflow_instance_id"] != "act" {
		t.Errorf("workflow_instance_id = %v", resp["workflow_instance_id"])
	}
	if m, ok := resp["findings"].(map[string]interface{}); !ok || m["ag"] == nil {
		t.Errorf("findings = %v, want agent entry", resp["findings"])
	}
	wf, ok := resp["workflow_findings"].(map[string]interface{})
	if !ok || wf["wk"] != "wv" {
		t.Fatalf("workflow_findings = %v", resp["workflow_findings"])
	}
	if _, ok := wf["_internal"]; ok {
		t.Error("_internal key must be filtered")
	}

	// No findings: workflow_findings is still an object.
	code, resp = getInstanceFindings(t, s, "wait")
	if code != 200 {
		t.Fatalf("empty status = %d", code)
	}
	if wf, ok := resp["workflow_findings"].(map[string]interface{}); !ok || len(wf) != 0 {
		t.Errorf("empty workflow_findings = %v, want {}", resp["workflow_findings"])
	}
}

func TestHandleGetInstanceFindings_Errors(t *testing.T) {
	s, database := newActiveWorkflowsServer(t)
	defer database.Close()
	if code, _ := getInstanceFindings(t, s, "nope"); code != http.StatusNotFound {
		t.Errorf("unknown status = %d, want 404", code)
	}
	if code, _ := getInstanceFindings(t, s, ""); code != http.StatusBadRequest {
		t.Errorf("empty iid status = %d, want 400", code)
	}
}
