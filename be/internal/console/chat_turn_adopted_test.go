package console

import (
	"testing"
	"time"

	"be/internal/spawner"
)

// An engine-initiated turn (background-task callback) marks the session
// running, so a message sent during it steers instead of starting a turn.
func TestChatService_EngineStartedTurn_MarksRunning(t *testing.T) {
	t.Parallel()
	svc, _, hub, factory := newChatTestService(t)

	sid, err := svc.Create("codex", "", "", chatTestProjectID, "", "", false)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	eng := factory.last()
	ch := subscribeChatSession(t, hub, sid)

	eng.emit(spawner.EngineEvent{Type: spawner.EventTurnStarted, SessionID: sid})
	waitForChatTurnState(t, ch, "running", 2*time.Second)

	if _, err := svc.SendMessage(sid, "mid callback"); err != nil {
		t.Fatalf("SendMessage during engine-started turn: %v", err)
	}
	if got := eng.turnCount(); got != 0 {
		t.Errorf("engine turn count = %d, want 0 (message must steer, not start a turn)", got)
	}

	eng.emit(spawner.EngineEvent{Type: spawner.EventTurnCompleted, SessionID: sid})
	waitForChatTurnState(t, ch, "idle", 2*time.Second)
	if _, err := svc.SendMessage(sid, "after"); err != nil {
		t.Fatalf("SendMessage after engine-started turn: %v", err)
	}
	if got := eng.turnCount(); got != 1 {
		t.Errorf("engine turn count = %d, want 1", got)
	}
}
