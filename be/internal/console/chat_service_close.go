package console

import (
	"context"
	"fmt"
	"strings"

	"be/internal/logger"
	"be/internal/repo"
	"be/internal/spawner"
)

// engineExited tears sess down after its engine's event channel closed
// (Stop, or the engine dying on its own). It only acts while sess is still
// the registered session for its id: a Close-initiated exit finds it gone
// (the row is never closed twice), and a late exit from a closed chat's old
// pump must not tear down a revived session now registered under the same id.
func (s *ChatService) engineExited(sess *chatSession) {
	sid := sess.id
	s.mu.Lock()
	current, ok := s.sessions[sid]
	ok = ok && current == sess
	if ok {
		delete(s.sessions, sid)
	}
	s.mu.Unlock()
	if !ok {
		return
	}
	if s.deps.RefineryMgr != nil {
		s.deps.RefineryMgr.Stop(sid)
	}
	spawner.FinalizeSessionCost(sid)
	spawner.DropProactiveRestartState(sid)
	dropToolSurface(sid)
	if _, err := repo.NewAgentSessionRepo(s.deps.Pool, s.deps.Clock).CloseConsoleChat(sid); err != nil {
		logger.Error(context.Background(), "console chat: close row after engine exit", "session_id", sid, "error", err)
	}
}

// Close stops the engine (its Events channel closing ends the event pump)
// and closes the DB row, killing its bearer token.
func (s *ChatService) Close(sid string) error {
	s.mu.Lock()
	sess, ok := s.sessions[sid]
	if ok {
		delete(s.sessions, sid)
	}
	s.mu.Unlock()
	if !ok {
		return ErrChatSessionNotFound
	}
	sess.getEngine().Stop()
	if s.deps.RefineryMgr != nil {
		s.deps.RefineryMgr.Stop(sid)
	}
	spawner.FinalizeSessionCost(sid)
	spawner.DropProactiveRestartState(sid)
	dropToolSurface(sid)
	if _, err := repo.NewAgentSessionRepo(s.deps.Pool, s.deps.Clock).CloseConsoleChat(sid); err != nil {
		return fmt.Errorf("close console_chat session: %w", err)
	}
	return nil
}

// CloseAuthenticated closes a live chat on behalf of a trusted local socket
// caller, guarding that the session belongs to the resolved project (mirrors
// AttachAuthenticated's guard).
func (s *ChatService) CloseAuthenticated(sid, projectID string) error {
	sess, ok := s.get(sid)
	if !ok {
		return ErrChatSessionNotFound
	}
	if !strings.EqualFold(sess.ProjectID(), projectID) {
		return ErrChatProjectMismatch
	}
	return s.Close(sid)
}
