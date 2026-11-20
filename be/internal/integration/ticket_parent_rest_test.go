package integration

import (
	"bytes"
	"encoding/json"
	"io"
	"net/http"
	"path/filepath"
	"testing"
	"time"

	"be/internal/db"
)

type parentRestEnv struct {
	base, dbPath string
	client       *http.Client
}

func newParentRestEnv(t *testing.T) *parentRestEnv {
	t.Helper()
	dbPath := filepath.Join(t.TempDir(), "test.db")
	if err := copyTemplateDB(dbPath); err != nil {
		t.Fatalf("copyTemplateDB: %v", err)
	}
	seedProject(t, dbPath, "myproj")
	seedProject(t, dbPath, "other")
	base, client := startAPIServer(t, dbPath)
	return &parentRestEnv{base: base, dbPath: dbPath, client: client}
}

func (e *parentRestEnv) do(t *testing.T, method, path, project, body string) (int, map[string]interface{}) {
	t.Helper()
	req, _ := http.NewRequest(method, e.base+path, bytes.NewBufferString(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Project", project)
	resp, err := e.client.Do(req)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	defer resp.Body.Close()
	raw, _ := io.ReadAll(resp.Body)
	var m map[string]interface{}
	_ = json.Unmarshal(raw, &m)
	return resp.StatusCode, m
}

func (e *parentRestEnv) create(t *testing.T, project, id, extra string) {
	t.Helper()
	body := `{"id":"` + id + `","title":"` + id + `","created_by":"t"` + extra + `}`
	if code, m := e.do(t, "POST", "/api/v1/tickets", project, body); code != http.StatusCreated {
		t.Fatalf("create %s: %d %v", id, code, m)
	}
}

func (e *parentRestEnv) patch(t *testing.T, project, id, body string) (int, map[string]interface{}) {
	t.Helper()
	return e.do(t, "PATCH", "/api/v1/tickets/"+id, project, body)
}

func (e *parentRestEnv) parent(t *testing.T, id string) interface{} {
	t.Helper()
	code, m := e.do(t, "GET", "/api/v1/tickets/"+id, "myproj", "")
	if code != http.StatusOK {
		t.Fatalf("GET %s: %d %v", id, code, m)
	}
	// response may wrap the ticket
	if tk, ok := m["ticket"].(map[string]interface{}); ok {
		m = tk
	}
	return m["parent_ticket_id"]
}

func TestTicketParentREST_SetChangeClear(t *testing.T) {
	e := newParentRestEnv(t)
	for _, id := range []string{"a-1", "b-1", "c-1"} {
		e.create(t, "myproj", id, "")
	}
	if code, m := e.patch(t, "myproj", "c-1", `{"parent_ticket_id":"a-1"}`); code != 200 {
		t.Fatalf("set: %d %v", code, m)
	}
	if p := e.parent(t, "c-1"); p != "a-1" {
		t.Errorf("parent = %v want a-1", p)
	}
	if code, m := e.patch(t, "myproj", "c-1", `{"parent_ticket_id":"B-1"}`); code != 200 {
		t.Fatalf("change (mixed case): %d %v", code, m)
	}
	if p := e.parent(t, "c-1"); p != "b-1" {
		t.Errorf("parent = %v want b-1", p)
	}
	if code, m := e.patch(t, "myproj", "c-1", `{"parent_ticket_id":""}`); code != 200 {
		t.Fatalf("clear: %d %v", code, m)
	}
	if p := e.parent(t, "c-1"); p != nil {
		t.Errorf("parent = %v want null", p)
	}
}

func TestTicketParentREST_Rejections(t *testing.T) {
	e := newParentRestEnv(t)
	e.create(t, "myproj", "a-1", "")
	e.create(t, "myproj", "b-1", `,"parent_ticket_id":"a-1"`)
	e.create(t, "other", "x-1", "")

	tests := []struct{ name, ticket, parent string }{
		{"missing", "a-1", "nope-1"},
		{"cross-project", "a-1", "x-1"},
		{"self", "a-1", "a-1"},
		{"cycle", "a-1", "b-1"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			code, m := e.patch(t, "myproj", tt.ticket, `{"parent_ticket_id":"`+tt.parent+`"}`)
			if code != http.StatusBadRequest {
				t.Errorf("status = %d (%v), want 400", code, m)
			}
		})
	}
	if p := e.parent(t, "a-1"); p != nil {
		t.Errorf("rejected updates changed parent: %v", p)
	}
	if code, _ := e.patch(t, "myproj", "zzz-9", `{"parent_ticket_id":"a-1"}`); code != http.StatusNotFound {
		t.Errorf("unknown ticket status = %d, want 404", code)
	}
	if code, _ := e.patch(t, "myproj", "a-1", `{"priority":9}`); code != http.StatusBadRequest {
		t.Errorf("bad priority status = %d, want 400", code)
	}
}

func TestTicketParentREST_Create(t *testing.T) {
	e := newParentRestEnv(t)
	e.create(t, "myproj", "epic-1", "")
	e.create(t, "myproj", "kid-1", `,"parent_ticket_id":"EPIC-1"`)
	if p := e.parent(t, "kid-1"); p != "epic-1" {
		t.Errorf("parent = %v want epic-1", p)
	}
	code, _ := e.do(t, "POST", "/api/v1/tickets", "myproj", `{"title":"x","created_by":"t","parent_ticket_id":"nope-1"}`)
	if code != http.StatusBadRequest {
		t.Errorf("create with missing parent status = %d, want 400", code)
	}
	code, _ = e.do(t, "POST", "/api/v1/tickets", "nosuch", `{"title":"x","created_by":"t"}`)
	if code != http.StatusNotFound {
		t.Errorf("create in unknown project status = %d, want 404", code)
	}
}

func TestTicketParentREST_UnchangedDanglingParentNoop(t *testing.T) {
	e := newParentRestEnv(t)
	e.create(t, "myproj", "a-1", "")
	database, err := db.OpenPathExisting(e.dbPath)
	if err != nil {
		t.Fatal(err)
	}
	_, err = database.Exec(`UPDATE tickets SET parent_ticket_id='ghost', updated_at=? WHERE id='a-1'`, time.Now().UTC().Format(time.RFC3339Nano))
	database.Close()
	if err != nil {
		t.Fatal(err)
	}
	if code, m := e.patch(t, "myproj", "a-1", `{"title":"renamed","parent_ticket_id":"ghost"}`); code != 200 {
		t.Errorf("status = %d %v, want 200", code, m)
	}
}
