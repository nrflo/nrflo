package refinery

import (
	"context"
	"strings"
	"testing"
	"time"

	"be/internal/clock"
	"be/internal/repo"
)

// TestForceConsoleFold_BypassesGateWithoutSidecar: a barely-used chat with no
// running sidecar still gets a digest of its whole history when forced.
func TestForceConsoleFold_BypassesGateWithoutSidecar(t *testing.T) {
	pool := newTestPool(t)
	clk := clock.NewTest(time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC))
	sessionID, projectID := "sess-force", "proj-force"
	seedConsoleChatSession(t, pool, sessionID, projectID)
	if _, err := pool.Exec(`UPDATE agent_sessions SET context_left = 99 WHERE id = ?`, sessionID); err != nil {
		t.Fatal(err)
	}
	seedMessagesWithCategory(t, pool, clk, sessionID, repo.MessageEntry{Content: "first prompt", Category: "user_input"})

	mgr := NewManager(pool, clk)
	prov := newCapturingProvider("forced digest")
	stubBuildProvider(t, prov)

	mgr.ForceConsoleFold(context.Background(), sessionID, projectID)

	if !strings.Contains(prov.lastUserText(), "first prompt") {
		t.Errorf("fold text = %q, want the conversation", prov.lastUserText())
	}
	d, err := mgr.digestRepo.Get(sessionID)
	if err != nil || d == nil || d.Content != "forced digest" {
		t.Fatalf("digest = %+v err=%v", d, err)
	}
}
