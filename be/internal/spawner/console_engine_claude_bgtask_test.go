package spawner

import (
	"context"
	"slices"
	"testing"
)

func drainEventTypes(e *claudeEngine) []EventType {
	var got []EventType
	for {
		select {
		case ev := <-e.events:
			got = append(got, ev.Type)
		default:
			return got
		}
	}
}

// TestClaudeEngine_LaunchEnvSetsAutoBackground: the console claude CLI is
// launched with the auto-background threshold so long foreground Bash calls
// move to the background instead of pinning the turn.
func TestClaudeEngine_LaunchEnvSetsAutoBackground(t *testing.T) {
	e, mgr := startTestClaudeEngine(t, &testSink{}, nil, EngineSpec{SessionID: "sess-bg-env", Env: []string{"A=1"}})
	t.Cleanup(e.Stop)
	want := "CLAUDE_CODE_AUTO_BACKGROUND_TIMEOUT_MS=" + consoleClaudeAutoBackgroundMs
	mgr.mu.Lock()
	launchEnv, createEnv := mgr.registeredLaunches["sess-bg-env"].Env, mgr.lastEnv["sess-bg-env"]
	mgr.mu.Unlock()
	for name, env := range map[string][]string{"launch": launchEnv, "create": createEnv} {
		if !slices.Contains(env, want) || !slices.Contains(env, "A=1") {
			t.Errorf("%s env = %v, want base env plus %s", name, env, want)
		}
	}
}

// TestClaudeEngine_TaskNotificationWhileIdle_AdoptsTurn: a CLI-initiated
// prompt while idle (background-task callback) becomes a tracked turn — it
// is not claimed as own, emits EventTurnStarted, accepts steering, and its
// Stop pairs with EventTurnCompleted.
func TestClaudeEngine_TaskNotificationWhileIdle_AdoptsTurn(t *testing.T) {
	e, _ := startTestClaudeEngine(t, &testSink{}, nil, EngineSpec{SessionID: "sess-bg-adopt"})
	t.Cleanup(e.Stop)
	drainEventTypes(e)

	if own := e.NotifyUserPrompt("<task-notification>\n<task-id>b1</task-id>\n</task-notification>"); own {
		t.Fatal("task notification claimed as own echo")
	}
	if got := drainEventTypes(e); !slices.Contains(got, EventTurnStarted) {
		t.Fatalf("events = %v, want turn_started", got)
	}
	if err := e.SendUserTurn(context.Background(), UserTurn{Text: "hi"}); err != ErrTurnActive {
		t.Fatalf("SendUserTurn during adopted turn = %v, want ErrTurnActive", err)
	}
	if err := e.SteerUserTurn(context.Background(), UserTurn{Text: "steer"}); err != nil {
		t.Fatalf("SteerUserTurn during adopted turn: %v", err)
	}

	e.NotifyTurnEnd()
	if got := drainEventTypes(e); !slices.Contains(got, EventTurnCompleted) {
		t.Fatalf("events = %v, want turn_completed", got)
	}
	if err := e.SendUserTurn(context.Background(), UserTurn{Text: "after"}); err != nil {
		t.Fatalf("SendUserTurn after adopted turn ended: %v", err)
	}
}

// TestClaudeEngine_ForeignPromptMidTurn_NoExtraStart: a foreign prompt while
// a turn is already active (steer echo, queued input) emits no second start.
func TestClaudeEngine_ForeignPromptMidTurn_NoExtraStart(t *testing.T) {
	e, _ := startTestClaudeEngine(t, &testSink{}, nil, EngineSpec{SessionID: "sess-bg-mid"})
	t.Cleanup(e.Stop)
	if err := e.SendUserTurn(context.Background(), UserTurn{Text: "first"}); err != nil {
		t.Fatalf("SendUserTurn: %v", err)
	}
	drainEventTypes(e)
	e.NotifyUserPrompt("<task-notification>x</task-notification>")
	if got := drainEventTypes(e); slices.Contains(got, EventTurnStarted) {
		t.Fatalf("events = %v, want no extra turn_started", got)
	}
}
