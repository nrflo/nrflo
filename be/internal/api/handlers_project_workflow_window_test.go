package api

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"be/internal/db"
)

func insertWindowWFI(t *testing.T, database *db.DB, id, projectID, workflowID, status string, created time.Time) {
	t.Helper()
	ts := created.UTC().Format(time.RFC3339Nano)
	if _, err := database.Exec(`INSERT INTO workflow_instances (id, project_id, ticket_id, workflow_id, status, scope_type, created_at, updated_at)
		VALUES (?, ?, '', ?, ?, 'project', ?, ?)`, id, projectID, workflowID, status, ts, ts); err != nil {
		t.Fatalf("insertWindowWFI(%s): %v", id, err)
	}
}

// seedWindowProject: 25 terminal t00(oldest)..t24 + active "act" + waiting "wait".
func seedWindowProject(t *testing.T, database *db.DB) {
	t.Helper()
	seedProjectOnly(t, database, "wp", "WP", "wf", "project")
	seedWorkflowOnly(t, database, "wp", "_delegate_host", "project")
	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	statuses := []string{"completed", "failed", "project_completed"}
	for i := 0; i < 25; i++ {
		insertWindowWFI(t, database, fmt.Sprintf("t%02d", i), "wp", "wf", statuses[i%3], base.Add(time.Duration(i)*time.Minute))
	}
	insertWindowWFI(t, database, "act", "wp", "wf", "active", base.Add(-time.Hour))
	insertWindowWFI(t, database, "wait", "wp", "wf", "waiting", base.Add(time.Hour))
}

func getWindow(t *testing.T, s *Server, query string) (int, map[string]interface{}) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/projects/wp/workflow"+query, nil)
	req.SetPathValue("id", "wp")
	rr := httptest.NewRecorder()
	s.handleGetProjectWorkflow(rr, req)
	var resp map[string]interface{}
	if err := json.NewDecoder(rr.Body).Decode(&resp); err != nil {
		t.Fatalf("decode (%d): %v", rr.Code, err)
	}
	return rr.Code, resp
}

func allWF(t *testing.T, resp map[string]interface{}) map[string]interface{} {
	t.Helper()
	m, ok := resp["all_workflows"].(map[string]interface{})
	if !ok {
		t.Fatalf("all_workflows = %T", resp["all_workflows"])
	}
	return m
}

func TestHandleGetProjectWorkflow_Window(t *testing.T) {
	s, database := newActiveWorkflowsServer(t)
	defer database.Close()
	seedWindowProject(t, database)

	code, resp := getWindow(t, s, "")
	if code != 200 {
		t.Fatalf("status = %d", code)
	}
	all := allWF(t, resp)
	if len(all) != 22 {
		t.Errorf("all_workflows = %d, want 22", len(all))
	}
	if resp["has_more_history"] != true || resp["next_before"] != "t05" {
		t.Errorf("has_more=%v next=%v, want true/t05", resp["has_more_history"], resp["next_before"])
	}
	for i := 0; i < 5; i++ {
		if _, ok := all[fmt.Sprintf("t%02d", i)]; ok {
			t.Errorf("t%02d should be outside window", i)
		}
	}
	for id, v := range all {
		st := v.(map[string]interface{})
		if _, ok := st["findings"]; ok {
			t.Errorf("%s has findings key", id)
		}
		if _, ok := st["workflow_findings"]; ok {
			t.Errorf("%s has workflow_findings key", id)
		}
	}
	state := resp["state"].(map[string]interface{})
	if state["instance_id"] != "wait" {
		t.Errorf("default state = %v, want newest (wait)", state["instance_id"])
	}

	// Cursor page: remaining 5 terminal, no active.
	code, resp = getWindow(t, s, "?before=t05")
	if code != 200 {
		t.Fatalf("cursor status = %d", code)
	}
	all = allWF(t, resp)
	if len(all) != 5 {
		t.Errorf("cursor page = %d, want 5", len(all))
	}
	if _, ok := all["act"]; ok {
		t.Error("cursor page must not include active")
	}
	if nb, _ := resp["next_before"].(string); resp["has_more_history"] != false || nb != "" {
		t.Errorf("has_more=%v next=%v, want false/nil", resp["has_more_history"], resp["next_before"])
	}
}

func TestHandleGetProjectWorkflow_WindowCursorErrors(t *testing.T) {
	s, database := newActiveWorkflowsServer(t)
	defer database.Close()
	seedWindowProject(t, database)
	seedProjectOnly(t, database, "other", "Other", "wf", "project")
	insertWindowWFI(t, database, "foreign", "other", "wf", "completed", time.Now())

	for _, c := range []string{"unknown", "foreign"} {
		if code, _ := getWindow(t, s, "?before="+c); code != http.StatusBadRequest {
			t.Errorf("before=%s status = %d, want 400", c, code)
		}
	}
}

func TestHandleGetProjectWorkflow_WindowLimit(t *testing.T) {
	s, database := newActiveWorkflowsServer(t)
	defer database.Close()
	seedWindowProject(t, database)

	for _, tc := range []struct {
		q    string
		want int
	}{{"?limit=5", 7}, {"?limit=abc", 22}, {"?limit=500", 27}} {
		_, resp := getWindow(t, s, tc.q)
		if got := len(allWF(t, resp)); got != tc.want {
			t.Errorf("%s all_workflows = %d, want %d", tc.q, got, tc.want)
		}
	}
}

func TestHandleGetProjectWorkflow_WindowPinned(t *testing.T) {
	s, database := newActiveWorkflowsServer(t)
	defer database.Close()
	seedWindowProject(t, database)

	_, resp := getWindow(t, s, "?instance_id=t00")
	if _, ok := allWF(t, resp)["t00"]; !ok {
		t.Error("pinned t00 missing from all_workflows")
	}
	if st := resp["state"].(map[string]interface{}); st["instance_id"] != "t00" {
		t.Errorf("state = %v, want t00", st["instance_id"])
	}
}

func TestHandleGetProjectWorkflow_WindowHiddenDoNotDisplace(t *testing.T) {
	s, database := newActiveWorkflowsServer(t)
	defer database.Close()
	seedProjectOnly(t, database, "wp", "WP", "wf", "project")
	seedWorkflowOnly(t, database, "wp", "_delegate_host", "project")
	seedWorkflowOnly(t, database, "wp", "old-only", "project")
	base := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
	insertWindowWFI(t, database, "oldwf", "wp", "old-only", "completed", base.Add(-48*time.Hour))
	for i := 0; i < 20; i++ {
		insertWindowWFI(t, database, fmt.Sprintf("v%02d", i), "wp", "wf", "completed", base.Add(time.Duration(i)*time.Minute))
	}
	for i := 0; i < 30; i++ {
		insertWindowWFI(t, database, fmt.Sprintf("h%02d", i), "wp", "_delegate_host", "completed", base.Add(time.Duration(100+i)*time.Minute))
	}
	_, resp := getWindow(t, s, "")
	all := allWF(t, resp)
	if len(all) != 20 {
		t.Errorf("all_workflows = %d, want 20 visible", len(all))
	}
	names, _ := resp["workflows"].([]interface{})
	if len(names) != 2 || names[0] != "old-only" || names[1] != "wf" {
		t.Errorf("workflows = %v, want [old-only wf]", names)
	}
}
