package repo

import (
	"database/sql"
	"testing"

	"be/internal/clock"
	"be/internal/model"
)

func TestConsoleChatRecent_ExtrasAndReopen(t *testing.T) {
	pool := newTestPool(t)
	if _, err := pool.Exec(`INSERT INTO projects (id, name, created_at, updated_at) VALUES ('p', 'P', datetime('now'), datetime('now'))`); err != nil {
		t.Fatal(err)
	}
	r := NewAgentSessionRepo(pool, clock.Real())
	for _, id := range []string{"chat-a", "chat-b"} {
		if err := r.Create(&model.AgentSession{
			ID: id, ProjectID: "p", Phase: "console_chat", NodeID: "console_chat", AgentType: "console_chat",
			Status: model.AgentSessionUserInteractive, Kind: model.AgentSessionKindConsoleChat,
			SpawnToken: sql.NullString{String: "tok-" + id, Valid: true},
		}); err != nil {
			t.Fatalf("create %s: %v", id, err)
		}
	}
	if err := r.SetConsoleStart("chat-a", "main", "high"); err != nil {
		t.Fatal(err)
	}
	msgs := NewAgentMessageRepo(pool, clock.Real())
	if err := msgs.InsertBatch("chat-a", []MessageEntry{{Content: "hi"}}); err != nil {
		t.Fatal(err)
	}

	extras, err := r.ConsoleChatExtrasByIDs([]string{"chat-a", "chat-b"})
	if err != nil {
		t.Fatal(err)
	}
	if a := extras["chat-a"]; a.Branch != "main" || a.Effort != "high" || a.LastActivityAt == "" {
		t.Errorf("chat-a extras = %+v", a)
	}
	if b := extras["chat-b"]; b.Branch != "" || b.Effort != "" || b.LastActivityAt != "" {
		t.Errorf("chat-b extras = %+v", b)
	}

	if ok, err := r.ReopenConsoleChat("chat-a", "tok-new"); err != nil || ok {
		t.Fatalf("reopen of a live chat = %v/%v, want no-op", ok, err)
	}
	if _, err := r.CloseConsoleChat("chat-a"); err != nil {
		t.Fatal(err)
	}
	if ok, err := r.ReopenConsoleChat("chat-a", "tok-new"); err != nil || !ok {
		t.Fatalf("reopen closed = %v/%v", ok, err)
	}
	row, err := r.GetConsoleChat("chat-a")
	if err != nil || row.Status != model.AgentSessionUserInteractive || row.EndedAt.Valid || row.SpawnToken.String != "tok-new" {
		t.Fatalf("reopened row = %+v err=%v", row, err)
	}
}
