package consoleui

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
)

func TestClient_Rotate_PostsChatRoute(t *testing.T) {
	var gotMethod, gotPath string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod, gotPath = r.Method, r.URL.Path
		_, _ = w.Write([]byte(`{"tokens_before":142000,"tokens_after":3200}`))
	}))
	t.Cleanup(srv.Close)

	res, err := NewClient(Config{BaseURL: srv.URL, Session: "sess-1"}).Rotate(context.Background())
	if err != nil {
		t.Fatalf("Rotate: %v", err)
	}
	if gotMethod != http.MethodPost || gotPath != "/api/v1/console/chats/sess-1/rotate" {
		t.Errorf("request = %s %s", gotMethod, gotPath)
	}
	if res.TokensBefore != 142000 || res.TokensAfter != 3200 {
		t.Errorf("result = %+v", res)
	}
}

func TestRotateCommand_EnterDispatchesWithoutSending(t *testing.T) {
	m := invokeTestModel("/rotate", nil, nil, false)
	cmd, handled := m.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if !handled || cmd == nil {
		t.Fatalf("enter on /rotate: handled=%v cmd=%v", handled, cmd != nil)
	}
	if m.pendingUser != "" || m.input.Value() != "" {
		t.Errorf("rotate must not send a turn: pendingUser=%q input=%q", m.pendingUser, m.input.Value())
	}
	if !strings.HasPrefix(m.notice, "rotating") {
		t.Errorf("notice = %q", m.notice)
	}
	m.applyRotateResult(rotateResultMsg{err: errors.New("409 no digest")})
	if m.notice != "" || !strings.Contains(m.lastErr, "no digest") {
		t.Errorf("after error: notice=%q lastErr=%q", m.notice, m.lastErr)
	}
}

func TestContextRotatedEvent_QueuesScrollbackLine(t *testing.T) {
	m := &model{detail: ChatDetail{SessionID: "s1"}, deltas: map[string]string{}}
	data := map[string]json.RawMessage{
		"session_id": json.RawMessage(`"s1"`), "tokens_before": json.RawMessage(`142000`), "tokens_after": json.RawMessage(`3200`),
	}
	events := []Event{{Type: "console.context_rotated", SessionID: "s1", Data: data}}
	m.applyStream(streamUpdate{Events: events})
	if len(m.deferredSummaries) != 1 || !strings.HasPrefix(m.deferredSummaries[0], "↻ context rotated · 142.0k → 3.2k tokens · ") {
		t.Fatalf("deferredSummaries = %q", m.deferredSummaries)
	}
	if !needsHistory(events) {
		t.Error("a rotation must trigger the history reload that prints the line")
	}
	if got := rotatedSummary(1500, 0, time.Date(2026, 1, 1, 9, 5, 0, 0, time.Local)); got != "↻ context rotated · 1.5k → 0 tokens · 09:05" {
		t.Errorf("rotatedSummary = %q", got)
	}
}

func TestRotateCommand_EnterOnPartialSuggestionRuns(t *testing.T) {
	m := invokeTestModel("/ro", nil, nil, false)
	if !m.suggestionsOpen() || m.suggestionMatches()[0].Name != rotateDirectiveName {
		t.Fatalf("matches = %v, want rotate first", m.suggestionMatches())
	}
	cmd, _ := m.handleKey(tea.KeyPressMsg{Code: tea.KeyEnter})
	if cmd == nil || m.pendingUser != "" {
		t.Fatalf("enter on the rotate suggestion must run it, cmd=%v pendingUser=%q", cmd != nil, m.pendingUser)
	}
}
