package console

import (
	"errors"
	"runtime"
	"testing"
	"time"

	"be/internal/model"
	"be/internal/repo"
	"be/internal/spawner"
	"be/internal/ws"
)

// TestChatService_RotateNow_SwapsEngineAndResetsContext: a manual rotation
// below the threshold swaps in a fresh engine seeded with the digest, resets
// context (row + push), and the retired engine's pump must not close the chat.
func TestChatService_RotateNow_SwapsEngineAndResetsContext(t *testing.T) {
	t.Parallel()
	svc, pool, hub, factory := newChatTestService(t)
	sid, err := svc.Create("claude", "opus-4-6", "high", chatTestProjectID, "", "", false)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	sess, _ := svc.get(sid)
	sess.noteContextLeft(80)
	if _, err := repo.NewRefineryDigestRepo(pool, svc.deps.Clock).Upsert(sid, chatTestProjectID, "digest-seed"); err != nil {
		t.Fatalf("seed digest: %v", err)
	}
	ch := subscribeChatSession(t, hub, sid)

	res, err := svc.RotateNow(sid)
	if err != nil {
		t.Fatalf("RotateNow: %v", err)
	}
	if res.TokensBefore <= res.TokensAfter {
		t.Errorf("result = %+v, want tokens to drop", res)
	}
	if len(factory.engines) != 2 || factory.last().spec().SeededContext != "digest-seed" {
		t.Fatalf("engines=%d, want a second engine seeded with the digest", len(factory.engines))
	}
	if ev := waitForEventType(t, ch, ws.EventAgentContextUpdated, 2*time.Second); ev.Data["context_left"] != float64(100) {
		t.Errorf("context push = %+v, want context_left 100", ev.Data)
	}
	waitForEventType(t, ch, ws.EventConsoleContextRotated, 2*time.Second)

	// Give the retired engine's pump time to drain; the chat must survive.
	deadline := time.Now().Add(200 * time.Millisecond)
	for time.Now().Before(deadline) {
		if !svc.Live(sid) {
			t.Fatal("retired engine's pump tore down the rotated chat")
		}
		runtime.Gosched()
	}
	row, _ := repo.NewAgentSessionRepo(pool, svc.deps.Clock).GetConsoleChat(sid)
	if row.Status != model.AgentSessionUserInteractive || !row.ContextLeft.Valid || row.ContextLeft.Int64 != 100 {
		t.Errorf("row = status %s context %v, want live + 100", row.Status, row.ContextLeft)
	}
	if err := sess.guardIdle(); err != nil {
		t.Errorf("turn not released after rotation: %v", err)
	}
}

func TestChatService_RotateNow_NoDigest(t *testing.T) {
	t.Parallel()
	svc, _, _, factory := newChatTestService(t)
	sid, err := svc.Create("claude", "opus-4-6", "high", chatTestProjectID, "", "", false)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := svc.RotateNow(sid); !errors.Is(err, ErrNoRotationDigest) {
		t.Fatalf("err = %v, want ErrNoRotationDigest", err)
	}
	sess, _ := svc.get(sid)
	if err := sess.guardIdle(); err != nil || len(factory.engines) != 1 {
		t.Errorf("no-digest rotate must leave chat idle and unrotated (idle err=%v engines=%d)", err, len(factory.engines))
	}
}

func TestChatService_RotateNow_RefusedMidTurn(t *testing.T) {
	t.Parallel()
	svc, _, _, _ := newChatTestService(t)
	sid, err := svc.Create("claude", "opus-4-6", "high", chatTestProjectID, "", "", false)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	sess, _ := svc.get(sid)
	if err := sess.beginTurn(); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RotateNow(sid); !errors.Is(err, spawner.ErrTurnActive) {
		t.Fatalf("err = %v, want ErrTurnActive", err)
	}
	if _, err := svc.RotateNow("missing"); !errors.Is(err, ErrChatSessionNotFound) {
		t.Fatalf("unknown session err = %v", err)
	}
}

// TestChatService_RotateNow_ForcesFoldWhenDigestAbsent: with no digest yet,
// RotateNow forces a fold that creates one and the rotation proceeds.
func TestChatService_RotateNow_ForcesFoldWhenDigestAbsent(t *testing.T) {
	t.Parallel()
	mgr := &fakeRefineryLifecycle{}
	svc, pool, _, factory := newChatTestServiceWithRefinery(t, mgr)
	mgr.onFold = func(sid string) {
		if _, err := repo.NewRefineryDigestRepo(pool, svc.deps.Clock).Upsert(sid, chatTestProjectID, "forced"); err != nil {
			t.Errorf("upsert: %v", err)
		}
	}
	sid, err := svc.Create("claude", "opus-4-6", "high", chatTestProjectID, "", "", false)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := svc.RotateNow(sid); err != nil {
		t.Fatalf("RotateNow: %v", err)
	}
	if len(mgr.folded) != 1 || len(factory.engines) != 2 {
		t.Errorf("folded=%v engines=%d, want 1 forced fold and a rotated engine", mgr.folded, len(factory.engines))
	}
}
