package console

import (
	"context"

	"be/internal/service"
)

// RefineryLifecycle starts/stops a per-console-chat-session refinery sidecar.
// Satisfied by *refinery.Manager; declared here (not imported) so console
// never depends on the refinery package's internals — only this narrow
// lifecycle contract.
type RefineryLifecycle interface {
	Start(sessionID, projectID string)
	// Stop tears sessionID's sidecar down after a gate-bypassing final fold;
	// false when no sidecar was running.
	Stop(sessionID string) bool
	// Flush requests a bounded, best-effort synchronous fold of sessionID's
	// buffered events. No-op for a session that was never Started.
	Flush(ctx context.Context, sessionID string)
	// ForceConsoleFold synchronously folds sessionID into its digest, bypassing the
	// fold-start gate; works for a chat with no running sidecar.
	ForceConsoleFold(ctx context.Context, sessionID, projectID string)
	// Touch signals that new conversation content landed for sessionID, so a
	// live console sidecar's next fold picks up the agent_messages delta.
	// Non-blocking, no-op for a session that was never Started.
	Touch(sessionID string)
}

// touchRefinery signals sid's refinery sidecar (if wired) that new
// conversation content landed. Nil-safe, mirroring flushOriginRefinery
// (chat_service_sibling.go).
func (s *ChatService) touchRefinery(sessionID string) {
	if s.deps.RefineryMgr == nil {
		return
	}
	s.deps.RefineryMgr.Touch(sessionID)
}

// refineryEffective resolves whether the refinery sidecar should run for this
// chat: the per-create param wins outright, else the profile's RefineryDefault
// (t0-decider ships true), else the global refinery_enabled setting decides
// (default off).
func (s *ChatService) refineryEffective(paramEnabled, profileDefault bool) bool {
	if paramEnabled || profileDefault {
		return true
	}
	val, _ := service.NewGlobalSettingsService(s.deps.Pool, s.deps.Clock).Get("refinery_enabled")
	return val == "true"
}

// closeRefinery writes a close-time digest so a revived chat is seeded with
// the conversation: a running sidecar folds on Stop, a chat without one
// (refinery off) gets a forced one-off fold. Blocking — callers run it in a
// goroutine.
func (s *ChatService) closeRefinery(sid, projectID string) {
	if s.deps.RefineryMgr == nil {
		return
	}
	if !s.deps.RefineryMgr.Stop(sid) {
		s.forceFoldRefinery(sid, projectID)
	}
}
