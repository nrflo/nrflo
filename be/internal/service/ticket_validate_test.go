package service

import (
	"errors"
	"strings"
	"testing"

	"be/internal/types"
)

func strp(s string) *string { return &s }

func parentOfTicket(t *testing.T, svc *TicketService, project, id string) (string, bool) {
	t.Helper()
	tk, err := svc.Get(project, id)
	if err != nil {
		t.Fatalf("Get(%s): %v", id, err)
	}
	return tk.ParentTicketID.String, tk.ParentTicketID.Valid
}

func TestTicketUpdate_ParentSetChangeClear(t *testing.T) {
	t.Parallel()
	pool, svc := setupValidateRunnableDB(t, "proj")
	for _, id := range []string{"a", "b", "c"} {
		svcSeedTicket(t, pool, "proj", id, "open")
	}

	if err := svc.Update("proj", "c", &types.TicketUpdateRequest{ParentTicketID: strp("a")}); err != nil {
		t.Fatalf("set parent: %v", err)
	}
	if p, ok := parentOfTicket(t, svc, "proj", "c"); !ok || p != "a" {
		t.Errorf("parent = %q,%v want a", p, ok)
	}
	if err := svc.Update("proj", "c", &types.TicketUpdateRequest{ParentTicketID: strp(" B ")}); err != nil {
		t.Fatalf("change parent (mixed case, padded): %v", err)
	}
	if p, ok := parentOfTicket(t, svc, "proj", "c"); !ok || p != "b" {
		t.Errorf("parent = %q,%v want b", p, ok)
	}
	if err := svc.Update("proj", "c", &types.TicketUpdateRequest{ParentTicketID: strp("")}); err != nil {
		t.Fatalf("clear parent: %v", err)
	}
	if _, ok := parentOfTicket(t, svc, "proj", "c"); ok {
		t.Errorf("parent still set after clear")
	}
	// nil leaves parent untouched
	_ = svc.Update("proj", "c", &types.TicketUpdateRequest{ParentTicketID: strp("a")})
	if err := svc.Update("proj", "c", &types.TicketUpdateRequest{Title: strp("renamed")}); err != nil {
		t.Fatalf("title update: %v", err)
	}
	if p, _ := parentOfTicket(t, svc, "proj", "c"); p != "a" {
		t.Errorf("parent = %q after title-only update, want a", p)
	}
}

func TestTicketUpdate_ParentRejections(t *testing.T) {
	t.Parallel()
	pool, svc := setupValidateRunnableDB(t, "proj")
	for _, id := range []string{"a", "b", "c"} {
		svcSeedTicket(t, pool, "proj", id, "open")
	}
	now := "2026-01-01T00:00:00Z"
	if _, err := pool.Exec(`INSERT INTO projects (id, name, root_path, created_at, updated_at) VALUES ('other','other','/tmp/o',?,?)`, now, now); err != nil {
		t.Fatal(err)
	}
	svcSeedTicket(t, pool, "other", "x", "open")
	// chain: c -> b -> a
	_ = svc.Update("proj", "b", &types.TicketUpdateRequest{ParentTicketID: strp("a")})
	_ = svc.Update("proj", "c", &types.TicketUpdateRequest{ParentTicketID: strp("b")})

	tests := []struct {
		name, ticket, parent string
	}{
		{"missing", "a", "nope"},
		{"cross-project", "a", "x"},
		{"self", "a", "a"},
		{"self mixed case", "a", "A"},
		{"two-cycle", "a", "b"},
		{"three-cycle", "a", "c"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.Update("proj", tt.ticket, &types.TicketUpdateRequest{ParentTicketID: strp(tt.parent)})
			if err == nil {
				t.Fatalf("Update parent %q on %q: want error", tt.parent, tt.ticket)
			}
			if !errors.Is(err, ErrValidation) {
				t.Errorf("err = %v, want ErrValidation", err)
			}
			if strings.Contains(err.Error(), "not found") {
				t.Errorf("err %q must not contain 'not found'", err)
			}
		})
	}
	if _, ok := parentOfTicket(t, svc, "proj", "a"); ok {
		t.Errorf("rejected updates must not change parent")
	}
}

func TestTicketUpdate_UnchangedDanglingParentIsNoop(t *testing.T) {
	t.Parallel()
	pool, svc := setupValidateRunnableDB(t, "proj")
	svcSeedTicket(t, pool, "proj", "a", "open")
	if _, err := pool.Exec(`UPDATE tickets SET parent_ticket_id='ghost' WHERE id='a'`); err != nil {
		t.Fatal(err)
	}
	if err := svc.Update("proj", "a", &types.TicketUpdateRequest{Title: strp("t2"), ParentTicketID: strp("GHOST")}); err != nil {
		t.Fatalf("resending dangling parent: %v", err)
	}
	if err := svc.Update("proj", "a", &types.TicketUpdateRequest{ParentTicketID: strp("other-ghost")}); !errors.Is(err, ErrValidation) {
		t.Errorf("changing to a different missing parent err = %v, want ErrValidation", err)
	}
}

func TestTicketUpdate_CorruptCycleTerminates(t *testing.T) {
	t.Parallel()
	pool, svc := setupValidateRunnableDB(t, "proj")
	for _, id := range []string{"a", "b", "c", "d"} {
		svcSeedTicket(t, pool, "proj", id, "open")
	}
	// pre-existing corrupt loop b <-> c; d is outside it
	if _, err := pool.Exec(`UPDATE tickets SET parent_ticket_id='c' WHERE id='b'`); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(`UPDATE tickets SET parent_ticket_id='b' WHERE id='c'`); err != nil {
		t.Fatal(err)
	}
	if err := svc.Update("proj", "d", &types.TicketUpdateRequest{ParentTicketID: strp("b")}); err != nil {
		t.Errorf("attaching to corrupt chain should terminate and succeed: %v", err)
	}
}

func TestTicketUpdate_InvalidFields(t *testing.T) {
	t.Parallel()
	pool, svc := setupValidateRunnableDB(t, "proj")
	svcSeedTicket(t, pool, "proj", "a", "open")
	zero, five := 0, 5
	tests := []struct {
		name string
		req  types.TicketUpdateRequest
		want string
	}{
		{"status", types.TicketUpdateRequest{Status: strp("bogus")}, "invalid status"},
		{"type", types.TicketUpdateRequest{Type: strp("bogus")}, "invalid type"},
		{"priority low", types.TicketUpdateRequest{Priority: &zero}, "invalid priority"},
		{"priority high", types.TicketUpdateRequest{Priority: &five}, "invalid priority"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := svc.Update("proj", "a", &tt.req)
			if !errors.Is(err, ErrValidation) || !strings.Contains(err.Error(), tt.want) {
				t.Errorf("err = %v, want ErrValidation containing %q", err, tt.want)
			}
		})
	}
}

func TestTicketUpdate_UnknownTicket(t *testing.T) {
	t.Parallel()
	_, svc := setupValidateRunnableDB(t, "proj")
	err := svc.Update("proj", "missing", &types.TicketUpdateRequest{Title: strp("x")})
	if err == nil || !strings.Contains(err.Error(), "not found") || errors.Is(err, ErrValidation) {
		t.Errorf("err = %v, want plain not found", err)
	}
}

func TestTicketCreate_Parent(t *testing.T) {
	t.Parallel()
	pool, svc := setupValidateRunnableDB(t, "proj")
	svcSeedTicket(t, pool, "proj", "epic-1", "open")

	tk, err := svc.Create("proj", &types.TicketCreateRequest{ID: "Kid-1", Title: "k", ParentTicketID: "EPIC-1", CreatedBy: "me"})
	if err != nil {
		t.Fatalf("Create with parent: %v", err)
	}
	if tk.ParentTicketID.String != "epic-1" || tk.CreatedBy != "me" || tk.Priority != 2 {
		t.Errorf("ticket = %+v", tk)
	}

	for name, req := range map[string]*types.TicketCreateRequest{
		"missing parent": {Title: "x", ParentTicketID: "nope", CreatedBy: "me"},
		"self parent":    {ID: "s-1", Title: "x", ParentTicketID: "s-1", CreatedBy: "me"},
		"bad priority":   {Title: "x", Priority: 9, CreatedBy: "me"},
		"bad type":       {Title: "x", Type: "zzz", CreatedBy: "me"},
	} {
		if _, err := svc.Create("proj", req); !errors.Is(err, ErrValidation) {
			t.Errorf("%s: err = %v, want ErrValidation", name, err)
		}
	}
	if _, err := svc.Create("nosuchproj", &types.TicketCreateRequest{Title: "x", CreatedBy: "me"}); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Errorf("unknown project err = %v, want not found", err)
	}
}
