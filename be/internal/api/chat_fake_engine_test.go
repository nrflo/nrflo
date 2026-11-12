package api

import (
	"context"
	"sync"

	"be/internal/spawner"
)

// fakeConsoleEngine is the api package's own in-memory spawner.ConsoleEngine
// double (test files can't be imported across packages, so console's fake
// isn't reusable here) — no codex/claude binary, no PTY, no sleeps. It
// captures the spawner.Sink handed to it via EngineDeps so a test can
// simulate the Sink-level side effects (RecordHookMessage/
// BroadcastMessagesUpdated) a real engine performs when it parses an
// assistant-text hook line, which never goes through Events().
type fakeConsoleEngine struct {
	sink spawner.Sink

	events chan spawner.EngineEvent

	mu         sync.Mutex
	startSpec  spawner.EngineSpec
	stopped    bool
	turnActive bool
	yolo       bool
	turns      []string
	approvals  []struct {
		id       string
		decision spawner.ApprovalDecision
	}
	sessionAllowed []string    // returned by SessionApprovals
	revoked        []string    // tools passed to RevokeSessionApproval
	answers        [][2]string // (id, answer) pairs passed to AnswerQuestion
}

func newFakeConsoleEngine(sink spawner.Sink) *fakeConsoleEngine {
	return &fakeConsoleEngine{sink: sink, events: make(chan spawner.EngineEvent, 32)}
}

// fakeEngineFactory adapts newFakeConsoleEngine to the
// Server.consoleChatEngineFunc seam, recording every engine it constructs so
// a test can grab the instance behind a session it just created via the
// POST /api/v1/console/chats handler.
type fakeEngineFactory struct {
	mu      sync.Mutex
	engines []*fakeConsoleEngine
}

func (f *fakeEngineFactory) factory(_ string, deps spawner.EngineDeps) (spawner.ConsoleEngine, error) {
	eng := newFakeConsoleEngine(deps.Sink)
	f.mu.Lock()
	f.engines = append(f.engines, eng)
	f.mu.Unlock()
	return eng, nil
}

func (f *fakeEngineFactory) last() *fakeConsoleEngine {
	f.mu.Lock()
	defer f.mu.Unlock()
	if len(f.engines) == 0 {
		return nil
	}
	return f.engines[len(f.engines)-1]
}

func (f *fakeConsoleEngine) Name() string { return "fake" }

func (f *fakeConsoleEngine) UsesToolBridge() bool { return true }
func (f *fakeConsoleEngine) BackgroundTasks() int { return 0 }

func (f *fakeConsoleEngine) Start(_ context.Context, spec spawner.EngineSpec) error {
	f.mu.Lock()
	f.startSpec = spec
	f.yolo = spec.Yolo
	f.mu.Unlock()
	return nil
}

// SetYolo mirrors the real engines' contract: mutates the in-memory yolo
// state and never errors.
func (f *fakeConsoleEngine) SetYolo(on bool) error {
	f.mu.Lock()
	f.yolo = on
	f.mu.Unlock()
	return nil
}

func (f *fakeConsoleEngine) Yolo() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.yolo
}

func (f *fakeConsoleEngine) SendUserTurn(_ context.Context, turn spawner.UserTurn) error {
	f.mu.Lock()
	f.turns = append(f.turns, turn.Text)
	f.turnActive = true
	f.mu.Unlock()
	return nil
}

// SteerUserTurn behaves like a non-steering engine so the REST tests keep
// exercising the queue path.
func (f *fakeConsoleEngine) SteerUserTurn(context.Context, spawner.UserTurn) error {
	return spawner.ErrSteeringUnsupported
}

func (f *fakeConsoleEngine) Events() <-chan spawner.EngineEvent { return f.events }

// ReplyApproval mirrors the real engines' contract
// (console_engine_claude_approval.go, console_engine_codex_approval.go): after
// successfully forwarding the decision, the engine itself emits
// EventApprovalResolved — pumpChatEvents is the only thing that resolves the
// pending approval / pushes console_chat.approval_resolved, never
// ChatService.ReplyApproval directly.
func (f *fakeConsoleEngine) ReplyApproval(id string, decision spawner.ApprovalDecision) error {
	f.mu.Lock()
	f.approvals = append(f.approvals, struct {
		id       string
		decision spawner.ApprovalDecision
	}{id, decision})
	f.mu.Unlock()
	f.emit(spawner.EngineEvent{Type: spawner.EventApprovalResolved, ApprovalID: id, Decision: decision})
	return nil
}

// AnswerQuestion mirrors claudeEngine.AnswerQuestion's contract: on success
// the engine emits EventApprovalResolved with Decision=ApprovalAnswer.
func (f *fakeConsoleEngine) AnswerQuestion(id, answer string) error {
	f.mu.Lock()
	f.answers = append(f.answers, [2]string{id, answer})
	f.mu.Unlock()
	f.emit(spawner.EngineEvent{Type: spawner.EventApprovalResolved, ApprovalID: id, Decision: spawner.ApprovalAnswer, Text: answer})
	return nil
}

func (f *fakeConsoleEngine) InterruptTurn(context.Context) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	if !f.turnActive {
		return spawner.ErrNoActiveTurn
	}
	f.turnActive = false
	return nil
}

func (f *fakeConsoleEngine) SessionApprovals() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, len(f.sessionAllowed))
	copy(out, f.sessionAllowed)
	return out
}

// RevokeSessionApproval records the tool and drops it from sessionAllowed,
// mirroring the claude/api engines' idempotent revoke.
func (f *fakeConsoleEngine) RevokeSessionApproval(tool string) error {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.revoked = append(f.revoked, tool)
	kept := f.sessionAllowed[:0]
	for _, t := range f.sessionAllowed {
		if t != tool {
			kept = append(kept, t)
		}
	}
	f.sessionAllowed = kept
	return nil
}

func (f *fakeConsoleEngine) setSessionAllowed(tools ...string) {
	f.mu.Lock()
	f.sessionAllowed = tools
	f.mu.Unlock()
}

func (f *fakeConsoleEngine) Stop() {
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.stopped {
		return
	}
	f.stopped = true
	close(f.events)
}

func (f *fakeConsoleEngine) isStopped() bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	return f.stopped
}

// emit pushes ev onto Events() for chat_events.go's pump goroutine to consume.
func (f *fakeConsoleEngine) emit(ev spawner.EngineEvent) {
	f.events <- ev
}

// simulateAssistantText mimics what a real engine does internally on an
// assistant-text hook line: calling the Sink directly (never through
// Events()) to persist the message and push messages.updated.
func (f *fakeConsoleEngine) simulateAssistantText(sessionID, projectID, text string) {
	_, _, _, _ = f.sink.RecordHookMessage(sessionID, text, "assistant", "")
	f.sink.BroadcastMessagesUpdated(projectID, "", "", sessionID)
}
