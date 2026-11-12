package api

import (
	"errors"
	"net/http"

	"be/internal/console"
	"be/internal/spawner"
)

// handleRotateConsoleChat rotates a live chat's engine on demand (fresh
// engine seeded with the refinery digest, context reset).
// POST /api/v1/console/chats/{sid}/rotate
func (s *Server) handleRotateConsoleChat(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.loadConsoleChatSession(w, r)
	if !ok {
		return
	}
	res, err := s.consoleChat.RotateNow(sess.ID)
	switch {
	case err == nil:
		appendAudit(s, r, "console_chat.rotated", "agent_session", sess.ID, "{}")
		writeJSON(w, http.StatusOK, res)
	case errors.Is(err, console.ErrChatSessionNotFound):
		writeError(w, http.StatusNotFound, "console chat session not live")
	case errors.Is(err, spawner.ErrTurnActive):
		writeError(w, http.StatusConflict, "a turn is in progress; rotate when idle")
	case errors.Is(err, console.ErrNoRotationDigest), errors.Is(err, console.ErrBackgroundTasksRunning):
		writeError(w, http.StatusConflict, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}
