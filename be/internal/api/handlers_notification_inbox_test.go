package api

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"be/internal/model"
	"be/internal/repo"
)

func TestNotificationInboxHandlers(t *testing.T) {
	s := newNotificationServer(t)
	inbox := repo.NewNotificationInboxRepo(s.pool, s.clock)
	for _, project := range []string{"a", "b", ""} {
		if err := inbox.Insert(&model.InboxNotification{ProjectID: project, EventType: "orchestration.failed", Payload: []byte(`{"reason":"**Oops**"}`)}); err != nil {
			t.Fatal(err)
		}
	}
	rr := doNotifyRequest(t, s, s.handleNotificationInbox, http.MethodGet, "/api/v1/notifications", "a", "", nil)
	var result model.NotificationInbox
	if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil || rr.Code != 200 || result.Total != 1 {
		t.Fatalf("project inbox: %d %s %v", rr.Code, rr.Body.String(), err)
	}
	rr = doNotifyRequest(t, s, s.handleNotificationInboxRead, http.MethodPost, "/api/v1/notifications/read", "a", `{}`, nil)
	if rr.Code != 200 {
		t.Fatalf("read: %d %s", rr.Code, rr.Body.String())
	}
	rr = doNotifyRequest(t, s, s.handleNotificationInbox, http.MethodGet, "/api/v1/notifications/global", "a", "", nil)
	if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil || result.Total != 3 || result.Unread != 2 {
		t.Fatalf("global inbox: %s %v", rr.Body.String(), err)
	}
	rr = doNotifyRequest(t, s, s.handleNotificationInbox, http.MethodGet, "/api/v1/notifications", "", "", nil)
	if rr.Code != http.StatusBadRequest {
		t.Fatalf("missing scope: %d", rr.Code)
	}
}

func TestNotificationInboxStatusFilter(t *testing.T) {
	s := newNotificationServer(t)
	inbox := repo.NewNotificationInboxRepo(s.pool, s.clock)
	var first *model.InboxNotification
	for _, project := range []string{"a", "a", "b"} {
		n := &model.InboxNotification{ProjectID: project, EventType: "orchestration.failed", Payload: []byte(`{}`)}
		if err := inbox.Insert(n); err != nil {
			t.Fatal(err)
		}
		if first == nil {
			first = n
		}
	}
	if err := inbox.MarkRead(nil, first.ID); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		path          string
		project       string
		total, unread int
	}{
		{"/api/v1/notifications?status=unread", "a", 1, 1},
		{"/api/v1/notifications?status=read", "a", 1, 1},
		{"/api/v1/notifications?status=all", "a", 2, 1},
		{"/api/v1/notifications?status=", "a", 2, 1},
		{"/api/v1/notifications", "a", 2, 1},
		{"/api/v1/notifications/global?status=unread", "", 2, 2},
		{"/api/v1/notifications/global?status=read", "", 1, 2},
		{"/api/v1/notifications/global?status=all", "", 3, 2},
		{"/api/v1/notifications/global?status=", "", 3, 2},
	}
	for _, tc := range cases {
		rr := doNotifyRequest(t, s, s.handleNotificationInbox, http.MethodGet, tc.path, tc.project, "", nil)
		var result model.NotificationInbox
		if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil || rr.Code != http.StatusOK {
			t.Fatalf("%s: %d %s %v", tc.path, rr.Code, rr.Body.String(), err)
		}
		if result.Total != tc.total || result.Unread != tc.unread || len(result.Notifications) != tc.total {
			t.Errorf("%s: total=%d unread=%d rows=%d, want total=%d unread=%d", tc.path, result.Total, result.Unread, len(result.Notifications), tc.total, tc.unread)
		}
	}
	for _, tc := range []struct{ path, project string }{
		{"/api/v1/notifications?status=bogus", "a"},
		{"/api/v1/notifications?status=Unread", "a"},
		{"/api/v1/notifications/global?status=bogus", ""},
		{"/api/v1/notifications/global?status=Unread", ""},
	} {
		rr := doNotifyRequest(t, s, s.handleNotificationInbox, http.MethodGet, tc.path, tc.project, "", nil)
		if rr.Code != http.StatusBadRequest {
			t.Errorf("%s: %d, want 400", tc.path, rr.Code)
		}
	}
}

func TestNotificationInboxGlobalRejectsProjectPrincipals(t *testing.T) {
	s := newNotificationServer(t)
	for _, path := range []string{"/api/v1/notifications/global?status=bogus", "/api/v1/notifications/global/read"} {
		req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`))
		req = req.WithContext(context.WithValue(req.Context(), servicePrincipalKey, &ServicePrincipal{ProjectID: "a"}))
		rr := httptest.NewRecorder()
		if strings.HasSuffix(path, "/read") {
			s.handleNotificationInboxRead(rr, req)
		} else {
			s.handleNotificationInbox(rr, req)
		}
		if rr.Code != http.StatusForbidden {
			t.Fatalf("%s: %d %s", path, rr.Code, rr.Body.String())
		}
	}
}

func TestExactInboxNotificationScope(t *testing.T) {
	s := newNotificationServer(t)
	n := &model.InboxNotification{ProjectID: "a", EventType: "orchestration.completed", Payload: []byte(`{"reason":"done"}`)}
	if err := repo.NewNotificationInboxRepo(s.pool, s.clock).Insert(n); err != nil {
		t.Fatal(err)
	}
	rr := doNotifyRequest(t, s, s.handleGetInboxNotification, http.MethodGet, "/api/v1/notifications/"+n.ID, "b", "", map[string]string{"id": n.ID})
	if rr.Code != http.StatusNotFound {
		t.Fatalf("cross-project read: %d", rr.Code)
	}
	rr = doNotifyRequest(t, s, s.handleGetInboxNotification, http.MethodGet, "/api/v1/notifications/global/"+n.ID, "", "", map[string]string{"id": n.ID})
	if rr.Code != http.StatusOK {
		t.Fatalf("exact global item: %d %s", rr.Code, rr.Body.String())
	}
}

func TestNotificationInboxQueryCannotOverrideBearerScope(t *testing.T) {
	for _, principal := range []struct {
		key   contextKey
		value any
	}{
		{servicePrincipalKey, &ServicePrincipal{ProjectID: "a"}},
		{agentSessionKey, &model.AgentSession{ProjectID: "a"}},
	} {
		for _, path := range []string{"/api/v1/notifications?project=b", "/api/v1/notifications/read?project=b", "/api/v1/notifications/item?project=b"} {
			req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(`{}`))
			ctx := context.WithValue(req.Context(), projectKey, "a")
			req = req.WithContext(context.WithValue(ctx, principal.key, principal.value))
			rr := httptest.NewRecorder()
			_, ok := inboxProject(rr, req)
			if ok || rr.Code != http.StatusForbidden {
				t.Fatalf("%s escaped bearer scope: %d", path, rr.Code)
			}
		}
	}
}

func TestNotificationInboxDefaultPageSize(t *testing.T) {
	s := newNotificationServer(t)
	inbox := repo.NewNotificationInboxRepo(s.pool, s.clock)
	for i := 0; i < 21; i++ {
		if err := inbox.Insert(&model.InboxNotification{ProjectID: "a", EventType: "orchestration.completed", Payload: []byte(`{}`)}); err != nil {
			t.Fatal(err)
		}
	}
	for _, tc := range []struct {
		path string
		rows int
	}{
		{"/api/v1/notifications", 20},
		{"/api/v1/notifications?offset=20", 1},
		{"/api/v1/notifications?limit=100", 21},
	} {
		rr := doNotifyRequest(t, s, s.handleNotificationInbox, http.MethodGet, tc.path, "a", "", nil)
		var result model.NotificationInbox
		if err := json.Unmarshal(rr.Body.Bytes(), &result); err != nil || rr.Code != http.StatusOK {
			t.Fatalf("%s: %d %s %v", tc.path, rr.Code, rr.Body.String(), err)
		}
		if len(result.Notifications) != tc.rows || result.Total != 21 {
			t.Errorf("%s: rows=%d total=%d, want rows=%d total=21", tc.path, len(result.Notifications), result.Total, tc.rows)
		}
	}
}
