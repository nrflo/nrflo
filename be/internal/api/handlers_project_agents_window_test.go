package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"be/internal/db"
)

func insertWindowSession(t *testing.T, database *db.DB, id, wfi string) {
	t.Helper()
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := database.Exec(`INSERT INTO agent_sessions (id, project_id, ticket_id, workflow_instance_id, phase, agent_type, status, created_at, updated_at)
		VALUES (?, 'wp', '', ?, 'ph', 'ag', 'completed', ?, ?)`, id, wfi, now, now); err != nil {
		t.Fatalf("insert session %s: %v", id, err)
	}
}

func getAgents(t *testing.T, s *Server, query string) (int, map[string]interface{}) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/wp/agents"+query, nil)
	req.SetPathValue("id", "wp")
	rr := httptest.NewRecorder()
	s.handleGetProjectAgentSessions(rr, req)
	var resp map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode (%d): %v", rr.Code, err)
	}
	return rr.Code, resp
}

func sessionIDs(t *testing.T, resp map[string]interface{}) map[string]bool {
	t.Helper()
	list, ok := resp["sessions"].([]interface{})
	if !ok {
		t.Fatalf("sessions = %T", resp["sessions"])
	}
	m := map[string]bool{}
	for _, v := range list {
		m[v.(map[string]interface{})["id"].(string)] = true
	}
	return m
}

func TestHandleGetProjectAgentSessions_WindowScoped(t *testing.T) {
	s, database := newActiveWorkflowsServer(t)
	defer database.Close()
	seedWindowProject(t, database)
	insertWindowSession(t, database, "s-new", "t24")
	insertWindowSession(t, database, "s-act", "act")
	insertWindowSession(t, database, "s-old", "t00")

	code, resp := getAgents(t, s, "")
	if code != 200 {
		t.Fatalf("status = %d", code)
	}
	ids := sessionIDs(t, resp)
	if !ids["s-new"] || !ids["s-act"] || ids["s-old"] {
		t.Errorf("default sessions = %v, want s-new+s-act only", ids)
	}
	if _, ok := resp["findings"]; ok {
		t.Error("/agents response must not have findings key")
	}

	_, resp = getAgents(t, s, "?instance_id=t00")
	ids = sessionIDs(t, resp)
	if len(ids) != 1 || !ids["s-old"] {
		t.Errorf("instance_id sessions = %v, want only s-old", ids)
	}
	if _, ok := resp["findings"]; ok {
		t.Error("/agents?instance_id must not have findings key")
	}
}

func TestHandleGetProjectAgentSessions_Errors(t *testing.T) {
	s, database := newActiveWorkflowsServer(t)
	defer database.Close()
	seedWindowProject(t, database)
	seedProjectOnly(t, database, "other", "Other", "wf", "project")
	insertWindowWFI(t, database, "foreign", "other", "wf", "completed", time.Now())
	insertWindowWFI(t, database, "hid", "wp", "_delegate_host", "completed", time.Now())

	for _, q := range []string{"?instance_id=nope", "?instance_id=foreign", "?instance_id=hid"} {
		if code, _ := getAgents(t, s, q); code != http.StatusNotFound {
			t.Errorf("%s status = %d, want 404", q, code)
		}
	}
	if code, _ := getAgents(t, s, "?before=nope"); code != http.StatusBadRequest {
		t.Errorf("bad before status = %d, want 400", code)
	}
}
