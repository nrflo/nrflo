package api

import (
	"errors"
	"net/http"

	"be/internal/console"
)

// handleReviveConsoleChat restarts a closed chat's engine under its original
// session id (no-op when live). POST /api/v1/console/chats/{sid}/revive
func (s *Server) handleReviveConsoleChat(w http.ResponseWriter, r *http.Request) {
	sess, ok := s.loadConsoleChatSession(w, r)
	if !ok {
		return
	}
	if err := s.consoleChat.Revive(sess.ID); err != nil {
		if errors.Is(err, console.ErrChatSessionNotFound) {
			writeError(w, http.StatusNotFound, "console chat session not found")
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	appendAudit(s, r, "console_chat.revived", "agent_session", sess.ID, "{}")
	w.WriteHeader(http.StatusNoContent)
}
