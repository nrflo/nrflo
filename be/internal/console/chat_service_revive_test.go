package console

import (
	"strings"
	"testing"

	"be/internal/model"
	"be/internal/repo"
)

// TestChatService_AttachAuthenticated_RevivesClosedChat: attaching to a
// closed chat restarts it under the same id with a fresh bearer, reopens the
// row, and seeds the first turn with the chat's refinery digest.
func TestChatService_AttachAuthenticated_RevivesClosedChat(t *testing.T) {
	t.Parallel()
	svc, pool, _, engines := newChatTestService(t)
	sid, oldToken, err := svc.CreateAuthenticated("codex", "", "", chatTestProjectID, "", "", false)
	if err != nil {
		t.Fatalf("CreateAuthenticated: %v", err)
	}
	if err := svc.Close(sid); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := repo.NewRefineryDigestRepo(pool, svc.deps.Clock).Upsert(sid, chatTestProjectID, "we were fixing the parser"); err != nil {
		t.Fatalf("seed digest: %v", err)
	}

	token, err := svc.AttachAuthenticated(sid, chatTestProjectID)
	if err != nil {
		t.Fatalf("AttachAuthenticated (revive): %v", err)
	}
	if token == "" || token == oldToken {
		t.Errorf("revive must mint a fresh bearer, got %q (old %q)", token, oldToken)
	}
	if !svc.Live(sid) || len(engines.engines) != 2 {
		t.Fatalf("live=%v engines=%d, want a second engine for the same id", svc.Live(sid), len(engines.engines))
	}
	row, err := repo.NewAgentSessionRepo(pool, svc.deps.Clock).GetConsoleChat(sid)
	if err != nil || row.Status != model.AgentSessionUserInteractive || row.EndedAt.Valid || row.SpawnToken.String != token {
		t.Fatalf("row not reopened: %+v err=%v", row, err)
	}

	if _, err := svc.SendMessage(sid, "continue"); err != nil {
		t.Fatalf("SendMessage: %v", err)
	}
	texts := engines.last().turnTexts()
	if len(texts) != 1 || !strings.Contains(texts[0], "we were fixing the parser") || !strings.Contains(texts[0], "continue") {
		t.Errorf("first revived turn = %q, want digest seed + user text", texts)
	}
}

func TestChatService_Revive_RejectsOtherProject(t *testing.T) {
	t.Parallel()
	svc, _, _, _ := newChatTestService(t)
	sid, _, err := svc.CreateAuthenticated("codex", "", "", chatTestProjectID, "", "", false)
	if err != nil {
		t.Fatalf("CreateAuthenticated: %v", err)
	}
	if err := svc.Close(sid); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := svc.AttachAuthenticated(sid, "another-project"); err != ErrChatProjectMismatch {
		t.Fatalf("err = %v, want ErrChatProjectMismatch", err)
	}
	if svc.Live(sid) {
		t.Error("a rejected revive must not start an engine")
	}
}

func TestChatService_Catalog_ListsClosedChats(t *testing.T) {
	t.Parallel()
	svc, _, _, _ := newChatTestService(t)
	closed, err := svc.Create("codex", "", "", chatTestProjectID, "", "", false)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if err := svc.Close(closed); err != nil {
		t.Fatalf("Close: %v", err)
	}
	live, err := svc.Create("codex", "", "", chatTestProjectID, "", "", false)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	catalog, err := svc.Catalog(chatTestProjectID)
	if err != nil {
		t.Fatalf("Catalog: %v", err)
	}
	got := map[string]bool{}
	for _, s := range catalog.Sessions {
		got[s.SessionID] = s.Live
		if s.ProjectID != chatTestProjectID {
			t.Errorf("session %s project = %q", s.SessionID, s.ProjectID)
		}
	}
	if live2, ok := got[live]; !ok || !live2 {
		t.Errorf("live chat missing or not live: %v", got)
	}
	if closedLive, ok := got[closed]; !ok || closedLive {
		t.Errorf("closed chat missing or marked live: %v", got)
	}
}

// TestChatService_StaleExitDoesNotKillRevivedChat: the closed engine's pump
// teardown landing after a revive must leave the revived session alone.
func TestChatService_StaleExitDoesNotKillRevivedChat(t *testing.T) {
	t.Parallel()
	svc, pool, _, _ := newChatTestService(t)
	sid, _, err := svc.CreateAuthenticated("codex", "", "", chatTestProjectID, "", "", false)
	if err != nil {
		t.Fatalf("CreateAuthenticated: %v", err)
	}
	old, _ := svc.get(sid)
	if err := svc.Close(sid); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := svc.AttachAuthenticated(sid, chatTestProjectID); err != nil {
		t.Fatalf("revive: %v", err)
	}

	svc.engineExited(old)

	if !svc.Live(sid) {
		t.Fatal("stale exit tore down the revived session")
	}
	row, _ := repo.NewAgentSessionRepo(pool, svc.deps.Clock).GetConsoleChat(sid)
	if row.Status != model.AgentSessionUserInteractive {
		t.Errorf("revived row status = %s, want user_interactive", row.Status)
	}
}

// TestChatService_Revive_RestoresEffort: a revived chat starts with the
// reasoning-effort override it was created with, not the model default.
func TestChatService_Revive_RestoresEffort(t *testing.T) {
	t.Parallel()
	svc, _, _, engines := newChatTestService(t)
	sid, _, err := svc.CreateAuthenticated("claude", "opus-4-6", "high", chatTestProjectID, "", "", false)
	if err != nil {
		t.Fatalf("CreateAuthenticated: %v", err)
	}
	if err := svc.Close(sid); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := svc.AttachAuthenticated(sid, chatTestProjectID); err != nil {
		t.Fatalf("revive: %v", err)
	}
	if got := engines.last().spec().ReasoningEffort; got != "high" {
		t.Errorf("revived effort = %q, want high", got)
	}
	catalog, err := svc.Catalog(chatTestProjectID)
	if err != nil {
		t.Fatalf("Catalog: %v", err)
	}
	if len(catalog.Sessions) != 1 || catalog.Sessions[0].Effort != "high" {
		t.Errorf("catalog sessions = %+v, want effort high", catalog.Sessions)
	}
}

// TestChatService_Revive_UsesFreshCLISessionID: claude rejects a reused
// --session-id, so a revived engine must not inherit the chat id as its CLI id.
func TestChatService_Revive_UsesFreshCLISessionID(t *testing.T) {
	t.Parallel()
	svc, _, _, engines := newChatTestService(t)
	sid, _, err := svc.CreateAuthenticated("claude", "opus-4-6", "", chatTestProjectID, "", "", false)
	if err != nil {
		t.Fatalf("CreateAuthenticated: %v", err)
	}
	if got := engines.last().spec().CLISessionID; got != "" {
		t.Errorf("fresh chat CLISessionID = %q, want empty", got)
	}
	if err := svc.Close(sid); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := svc.AttachAuthenticated(sid, chatTestProjectID); err != nil {
		t.Fatalf("revive: %v", err)
	}
	spec := engines.last().spec()
	if spec.SessionID != sid || spec.CLISessionID == "" || spec.CLISessionID == sid {
		t.Errorf("revived spec SessionID=%q CLISessionID=%q, want SessionID=%q and a fresh CLI id", spec.SessionID, spec.CLISessionID, sid)
	}
}
