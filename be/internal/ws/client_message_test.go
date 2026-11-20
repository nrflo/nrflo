package ws

import (
	"encoding/json"
	"testing"
)

func TestClientMessageSubscribeBasic(t *testing.T) {
	jsonStr := `{"action":"subscribe","project_id":"proj-1","ticket_id":"ticket-1"}`
	var msg ClientMessage
	if err := json.Unmarshal([]byte(jsonStr), &msg); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if msg.Action != "subscribe" {
		t.Fatalf("expected action=subscribe, got %s", msg.Action)
	}
	if msg.ProjectID != "proj-1" {
		t.Fatalf("expected project_id=proj-1, got %s", msg.ProjectID)
	}
	if msg.TicketID != "ticket-1" {
		t.Fatalf("expected ticket_id=ticket-1, got %s", msg.TicketID)
	}
}

func TestClientMessageSubscribeProjectWide(t *testing.T) {
	jsonStr := `{"action":"subscribe","project_id":"proj-1","ticket_id":""}`
	var msg ClientMessage
	if err := json.Unmarshal([]byte(jsonStr), &msg); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if msg.Action != "subscribe" {
		t.Fatalf("expected action=subscribe, got %s", msg.Action)
	}
	if msg.ProjectID != "proj-1" {
		t.Fatalf("expected project_id=proj-1, got %s", msg.ProjectID)
	}
	if msg.TicketID != "" {
		t.Fatalf("expected empty ticket_id, got %s", msg.TicketID)
	}
}

func TestClientMessageUnsubscribe(t *testing.T) {
	jsonStr := `{"action":"unsubscribe","project_id":"proj-1","ticket_id":"ticket-1"}`
	var msg ClientMessage
	if err := json.Unmarshal([]byte(jsonStr), &msg); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if msg.Action != "unsubscribe" {
		t.Fatalf("expected action=unsubscribe, got %s", msg.Action)
	}
	if msg.ProjectID != "proj-1" {
		t.Fatalf("expected project_id=proj-1, got %s", msg.ProjectID)
	}
	if msg.TicketID != "ticket-1" {
		t.Fatalf("expected ticket_id=ticket-1, got %s", msg.TicketID)
	}
}

func TestClientMessageEmptyAction(t *testing.T) {
	jsonStr := `{"project_id":"proj-1","ticket_id":"ticket-1"}`
	var msg ClientMessage
	if err := json.Unmarshal([]byte(jsonStr), &msg); err != nil {
		t.Fatalf("failed to unmarshal: %v", err)
	}

	if msg.Action != "" {
		t.Fatalf("expected empty action, got %s", msg.Action)
	}
}

func TestClientMessageInvalidJSON(t *testing.T) {
	jsonStr := `{invalid json}`
	var msg ClientMessage
	if err := json.Unmarshal([]byte(jsonStr), &msg); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}
