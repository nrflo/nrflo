package tools_builtin

import (
	"strings"
	"testing"
)

func ticketParent(t *testing.T, e *builtinTestEnv, id string) (string, bool) {
	t.Helper()
	var p *string
	if err := e.pool.QueryRow(`SELECT parent_ticket_id FROM tickets WHERE id=?`, strings.ToLower(id)).Scan(&p); err != nil {
		t.Fatalf("read parent: %v", err)
	}
	if p == nil {
		return "", false
	}
	return *p, true
}

func updateParent(t *testing.T, e *builtinTestEnv, id, parent string) (string, bool) {
	t.Helper()
	out, isErr, err := invoke(t, e.env, "ticket_update", `{"ticket_id":"`+id+`","parent_id":"`+parent+`"}`)
	if err != nil {
		t.Fatalf("ticket_update Go err: %v", err)
	}
	return out, isErr
}

func TestTicketUpdate_ParentSetChangeClear(t *testing.T) {
	e := newBuiltinTestEnv(t)
	a := createTicket(t, e, `{"title":"A"}`)
	b := createTicket(t, e, `{"title":"B"}`)
	c := createTicket(t, e, `{"title":"C"}`)

	if out, isErr := updateParent(t, e, c, a); isErr {
		t.Fatalf("set parent: %q", out)
	}
	if p, ok := ticketParent(t, e, c); !ok || p != strings.ToLower(a) {
		t.Errorf("parent = %q,%v want %s", p, ok, a)
	}
	if out, isErr := updateParent(t, e, c, strings.ToUpper(b)); isErr {
		t.Fatalf("change parent (mixed case): %q", out)
	}
	if p, _ := ticketParent(t, e, c); p != strings.ToLower(b) {
		t.Errorf("parent = %q want %s", p, b)
	}
	if out, isErr := updateParent(t, e, c, ""); isErr {
		t.Fatalf("clear parent: %q", out)
	}
	if _, ok := ticketParent(t, e, c); ok {
		t.Errorf("parent should be NULL after clear")
	}
	if len(e.hub.events) != 6 {
		t.Errorf("events = %d, want 3 creates + 3 updates (one broadcast per call)", len(e.hub.events))
	}
}

func TestTicketUpdate_ParentRejected(t *testing.T) {
	e := newBuiltinTestEnv(t)
	a := createTicket(t, e, `{"title":"A"}`)
	b := createTicket(t, e, `{"title":"B"}`)
	mustExec(t, e.pool, `INSERT INTO projects (id, name, created_at, updated_at) VALUES ('other','other','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z')`)
	mustExec(t, e.pool, `INSERT INTO tickets (id, project_id, title, created_at, updated_at, created_by) VALUES ('x-1','other','X','2026-01-01T00:00:00Z','2026-01-01T00:00:00Z','t')`)
	if _, isErr := updateParent(t, e, b, a); isErr {
		t.Fatal("setup parent failed")
	}

	tests := []struct{ name, ticket, parent string }{
		{"missing", a, "nope-1"},
		{"cross-project", a, "x-1"},
		{"self", a, a},
		{"cycle", a, b},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, isErr := updateParent(t, e, tt.ticket, tt.parent)
			if !isErr || out == "" {
				t.Errorf("out=%q isErr=%v, want error", out, isErr)
			}
		})
	}
	if _, ok := ticketParent(t, e, a); ok {
		t.Errorf("rejected updates changed parent")
	}
}

func TestTicketUpdate_UnchangedDanglingParentWithTitle(t *testing.T) {
	e := newBuiltinTestEnv(t)
	a := createTicket(t, e, `{"title":"A"}`)
	mustExec(t, e.pool, `UPDATE tickets SET parent_ticket_id='ghost' WHERE id=?`, strings.ToLower(a))
	out, isErr, _ := invoke(t, e.env, "ticket_update", `{"ticket_id":"`+a+`","title":"new","parent_id":"ghost"}`)
	if isErr {
		t.Errorf("out=%q, want success for unchanged parent", out)
	}
}

func TestTicketUpdate_UnknownTicketWithParent(t *testing.T) {
	e := newBuiltinTestEnv(t)
	out, isErr := updateParent(t, e, "missing-1", "")
	if !isErr || !strings.Contains(out, "not found") {
		t.Errorf("out=%q isErr=%v, want not found error", out, isErr)
	}
}

func TestTicketCreate_ParentRejected(t *testing.T) {
	e := newBuiltinTestEnv(t)
	out, isErr, _ := invoke(t, e.env, "ticket_create", `{"title":"kid","parent_id":"nope-1"}`)
	if !isErr || out == "" {
		t.Errorf("out=%q isErr=%v, want error for missing parent", out, isErr)
	}
}
