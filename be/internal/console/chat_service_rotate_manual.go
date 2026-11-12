package console

import (
	"context"
	"errors"
	"time"

	"be/internal/ws"
)

// ErrNoRotationDigest: a manual rotation needs a refinery digest to seed the
// fresh engine; without one the rotation would wipe the conversation.
var ErrNoRotationDigest = errors.New("no conversation digest to seed a rotation (refinery unavailable or fold failed)")

// ErrRotationFailed: the rotation could not complete (another rotation in
// flight, or the replacement engine failed to build/start).
var ErrRotationFailed = errors.New("console rotation failed")

// ErrBackgroundTasksRunning: rotating replaces the CLI process, which would
// kill the chat's running background commands and drop their callbacks.
var ErrBackgroundTasksRunning = errors.New("background commands are still running; rotate after they report back")

// RotateResult reports the estimated context before and after a rotation.
type RotateResult struct {
	TokensBefore int `json:"tokens_before"`
	TokensAfter  int `json:"tokens_after"`
}

// RotateNow rotates sid's engine on demand, regardless of the context
// threshold: it holds the turn (prompts sent meanwhile queue), folds the
// refinery (forced, creating the digest when absent) so it is current, then runs the same rotate the
// automatic path uses (context reset, console.context_rotated push,
// restart accounting).
func (s *ChatService) RotateNow(sid string) (RotateResult, error) {
	sess, ok := s.get(sid)
	if !ok {
		return RotateResult{}, ErrChatSessionNotFound
	}
	if sess.getEngine().BackgroundTasks() > 0 {
		return RotateResult{}, ErrBackgroundTasksRunning
	}
	if err := sess.beginTurn(); err != nil {
		return RotateResult{}, err
	}
	pushSessionEvent(s.deps.WSHub, sid, sess.ProjectID(), ws.EventConsoleChatTurn, map[string]interface{}{"state": "running"})
	release := func() {
		sess.endTurn()
		pushSessionEvent(s.deps.WSHub, sid, sess.ProjectID(), ws.EventConsoleChatTurn, map[string]interface{}{"state": "idle"})
	}

	s.forceFoldRefinery(sid, sess.ProjectID())
	digest := s.originDigest(sid)
	if digest == "" {
		release()
		return RotateResult{}, ErrNoRotationDigest
	}
	before, _ := sess.currentTokens()
	if !s.rotate(sess, before, digest) {
		if s.Live(sid) {
			release()
		}
		return RotateResult{}, ErrRotationFailed
	}
	after, _ := sess.currentTokens()
	release()
	go s.flushQueuedPrompts(sess)
	return RotateResult{TokensBefore: before, TokensAfter: after}, nil
}

// manualFoldTimeout bounds the forced fold; a first fold covers the whole
// conversation so it gets more room than a sibling flush.
const manualFoldTimeout = 90 * time.Second

func (s *ChatService) forceFoldRefinery(sid, projectID string) {
	if s.deps.RefineryMgr == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), manualFoldTimeout)
	defer cancel()
	s.deps.RefineryMgr.ForceConsoleFold(ctx, sid, projectID)
}
