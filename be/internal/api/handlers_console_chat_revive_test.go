package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"be/internal/model"
)

func chatReviveReq(sid string) *http.Request {
	r := httptest.NewRequest(http.MethodPost, "/api/v1/console/chats/"+sid+"/revive", nil)
	r.SetPathValue("sid", sid)
	return r
}

func TestConsoleChatRevive_RestartsClosedChat(t *testing.T) {
	s, factory := newChatTestServer(t)
	seedConsoleProject(t, s, "proj-chat-revive")
	adminID := createTestUser(t, s, "chat-revive-admin@test.com", model.UserRoleAdmin, false)
	cookie := injectSession(t, s, adminID)
	sid, _ := createChatSession(t, s, factory, "proj-chat-revive", cookie)

	serve := func(h http.HandlerFunc, req *http.Request) int {
		req.AddCookie(cookie)
		rr := httptest.NewRecorder()
		s.sessionMgr.LoadAndSave(s.requireAuth(h)).ServeHTTP(rr, req)
		return rr.Code
	}
	if code := serve(s.handleCloseConsoleChat, chatCloseReq(sid)); code != http.StatusNoContent {
		t.Fatalf("close = %d", code)
	}
	if code := serve(s.handleReviveConsoleChat, chatReviveReq(sid)); code != http.StatusNoContent {
		t.Fatalf("revive = %d, want 204", code)
	}
	if !s.consoleChat.Live(sid) {
		t.Fatal("chat not live after revive")
	}
	if code := serve(s.handleReviveConsoleChat, chatReviveReq(sid)); code != http.StatusNoContent {
		t.Errorf("revive of a live chat = %d, want 204 no-op", code)
	}
	if code := serve(s.handleReviveConsoleChat, chatReviveReq("no-such-session")); code != http.StatusNotFound {
		t.Errorf("revive unknown = %d, want 404", code)
	}
}
