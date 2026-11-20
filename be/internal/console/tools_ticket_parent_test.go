package console

import (
	"encoding/json"
	"testing"

	"be/internal/model"
	"be/internal/service"
)

func seedEpicAndChild(t *testing.T, env *consoleTestEnv, epicID, childID string) {
	t.Helper()
	env.seedTicket(t, testProjectID, epicID, "open", "epic")
	env.seedTicket(t, testProjectID, childID, "open", "task")
	mustExec(t, env.pool, `UPDATE tickets SET parent_ticket_id = ? WHERE id = ? AND project_id = ?`,
		epicID, childID, testProjectID)
}

func TestTicketGet_IncludesParentTicketID(t *testing.T) {
	env := newConsoleTestEnv(t)
	seedEpicAndChild(t, env, "E-parent", "C-child")
	reg, err := BuildRegistry(env.deps, nil)
	if err != nil {
		t.Fatalf("BuildRegistry: %v", err)
	}
	toolEnv := NewToolEnv(env.deps, "sess-1", testProjectID, model.AgentSessionKindConsole)

	out, isErr, err := invoke(t, reg, toolEnv, "ticket_get", `{"ticket_id":"C-child"}`)
	if err != nil || isErr {
		t.Fatalf("ticket_get err=%v isErr=%v out=%s", err, isErr, out)
	}
	var row map[string]interface{}
	if jerr := json.Unmarshal([]byte(out), &row); jerr != nil {
		t.Fatalf("unmarshal: %v", jerr)
	}
	if row["parent_ticket_id"] != "E-parent" {
		t.Errorf("parent_ticket_id = %v, want E-parent", row["parent_ticket_id"])
	}

	out, isErr, err = invoke(t, reg, toolEnv, "ticket_get", `{"ticket_id":"E-parent"}`)
	if err != nil || isErr {
		t.Fatalf("ticket_get epic err=%v isErr=%v out=%s", err, isErr, out)
	}
	row = nil
	if jerr := json.Unmarshal([]byte(out), &row); jerr != nil {
		t.Fatalf("unmarshal: %v", jerr)
	}
	if row["parent_ticket_id"] != nil {
		t.Errorf("epic parent_ticket_id = %v, want null", row["parent_ticket_id"])
	}
}

func TestTicketCurrent_IncludesParentTicketID(t *testing.T) {
	env := newConsoleTestEnv(t)
	seedEpicAndChild(t, env, "E-parent", "C-child")
	sid, _, err := service.NewConsoleService(env.pool, env.clk).CreateSession(testProjectID, "C-child")
	if err != nil {
		t.Fatalf("CreateSession: %v", err)
	}
	reg, err := BuildRegistry(env.deps, nil)
	if err != nil {
		t.Fatalf("BuildRegistry: %v", err)
	}
	toolEnv := NewToolEnv(env.deps, sid, testProjectID, model.AgentSessionKindConsole)

	out, isErr, err := invoke(t, reg, toolEnv, "ticket_current", `{}`)
	if err != nil || isErr {
		t.Fatalf("ticket_current err=%v isErr=%v out=%s", err, isErr, out)
	}
	var resp struct {
		CurrentTicket map[string]interface{} `json:"current_ticket"`
	}
	if jerr := json.Unmarshal([]byte(out), &resp); jerr != nil {
		t.Fatalf("unmarshal: %v (out=%s)", jerr, out)
	}
	if resp.CurrentTicket["parent_ticket_id"] != "E-parent" {
		t.Errorf("current_ticket.parent_ticket_id = %v, want E-parent", resp.CurrentTicket["parent_ticket_id"])
	}
}
