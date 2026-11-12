package console

import (
	"errors"
	"testing"

	"be/internal/repo"
	"be/internal/service"
)

// Rotation replaces the CLI process; with background commands outstanding it
// must not fire (auto) and must refuse (manual).
func TestChatService_Rotation_DeferredWhileBackgroundTasksRun(t *testing.T) {
	t.Parallel()
	svc, pool, _, factory := newChatTestService(t)
	setProactiveRestartConsolePct(t, pool, "50")
	if err := service.NewGlobalSettingsService(pool, svc.deps.Clock).Set("proactive_restart_min_interval_sec", "0"); err != nil {
		t.Fatalf("set min interval: %v", err)
	}
	sid, err := svc.Create("claude", "opus-4-6", "high", chatTestProjectID, "", "", false)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if _, err := repo.NewRefineryDigestRepo(pool, svc.deps.Clock).Upsert(sid, chatTestProjectID, "digest"); err != nil {
		t.Fatalf("Upsert digest: %v", err)
	}
	sess, _ := svc.get(sid)
	sess.noteContextLeft(0)
	eng := factory.last()
	eng.setBackgroundTasks(1)

	if svc.maybeRotate(sess) {
		t.Error("maybeRotate fired with a background task running")
	}
	if _, err := svc.RotateNow(sid); !errors.Is(err, ErrBackgroundTasksRunning) {
		t.Errorf("RotateNow = %v, want ErrBackgroundTasksRunning", err)
	}
	if len(factory.engines) != 1 {
		t.Fatalf("engines = %d, want 1 (no rotation)", len(factory.engines))
	}

	eng.setBackgroundTasks(0)
	if !svc.maybeRotate(sess) {
		t.Error("maybeRotate did not fire once background tasks drained")
	}
}
