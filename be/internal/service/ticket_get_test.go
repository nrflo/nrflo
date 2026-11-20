package service

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestTicketGet_ParentTicketID(t *testing.T) {
	t.Parallel()
	pool, svc := setupValidateRunnableDB(t, "proj")
	svcSeedTicket(t, pool, "proj", "epic-1", "open")
	svcSeedTicket(t, pool, "proj", "child-1", "open")
	now := time.Now().UTC().Format(time.RFC3339Nano)
	if _, err := pool.Exec(`UPDATE tickets SET parent_ticket_id = 'epic-1', updated_at = ? WHERE id = 'child-1'`, now); err != nil {
		t.Fatalf("set parent: %v", err)
	}

	child, err := svc.Get("proj", "child-1")
	if err != nil {
		t.Fatalf("Get(child): %v", err)
	}
	if !child.ParentTicketID.Valid || child.ParentTicketID.String != "epic-1" {
		t.Errorf("child ParentTicketID = %+v, want epic-1", child.ParentTicketID)
	}
	b, err := json.Marshal(child)
	if err != nil {
		t.Fatalf("Marshal: %v", err)
	}
	var m map[string]interface{}
	if err := json.Unmarshal(b, &m); err != nil {
		t.Fatalf("Unmarshal: %v", err)
	}
	if m["parent_ticket_id"] != "epic-1" {
		t.Errorf("json parent_ticket_id = %v, want epic-1", m["parent_ticket_id"])
	}

	epic, err := svc.Get("proj", "epic-1")
	if err != nil {
		t.Fatalf("Get(epic): %v", err)
	}
	if epic.ParentTicketID.Valid {
		t.Errorf("epic ParentTicketID = %+v, want invalid", epic.ParentTicketID)
	}
}

func TestTicketGet_NotFound(t *testing.T) {
	t.Parallel()
	_, svc := setupValidateRunnableDB(t, "proj")
	_, err := svc.Get("proj", "missing")
	if err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("Get(missing) err = %v, want 'not found'", err)
	}
}
