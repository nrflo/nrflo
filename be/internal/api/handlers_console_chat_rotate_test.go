package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"be/internal/model"
)

func TestConsoleChatRotate_NoDigestConflictsAndUnknown404(t *testing.T) {
	s, factory := newChatTestServer(t)
	seedConsoleProject(t, s, "proj-chat-rotate")
	adminID := createTestUser(t, s, "chat-rotate-admin@test.com", model.UserRoleAdmin, false)
	cookie := injectSession(t, s, adminID)
	sid, _ := createChatSession(t, s, factory, "proj-chat-rotate", cookie)

	serve := func(id string) int {
		req := httptest.NewRequest(http.MethodPost, "/api/v1/console/chats/"+id+"/rotate", nil)
		req.SetPathValue("sid", id)
		req.AddCookie(cookie)
		rr := httptest.NewRecorder()
		s.sessionMgr.LoadAndSave(s.requireAuth(http.HandlerFunc(s.handleRotateConsoleChat))).ServeHTTP(rr, req)
		return rr.Code
	}
	if code := serve(sid); code != http.StatusConflict {
		t.Errorf("rotate without digest = %d, want 409", code)
	}
	if code := serve("no-such-session"); code != http.StatusNotFound {
		t.Errorf("rotate unknown = %d, want 404", code)
	}
}
