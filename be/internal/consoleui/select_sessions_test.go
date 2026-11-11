package consoleui

import (
	"testing"
	"time"

	"be/internal/types"
)

func TestSessionRow_ShowsProjectBranchSpanAndAge(t *testing.T) {
	t.Parallel()
	now, _ := time.Parse(time.RFC3339, "2026-11-11T12:00:00Z")
	ctx := 40
	row := sessionRow(types.ConsoleSessionOption{
		SessionID: "3f2a1b2c-9999", Engine: "claude", Model: "opus-5", Effort: "high", Live: true,
		ProjectID: "nrflo", Branch: "main", ContextLeft: &ctx, Profile: "t0-decider",
		StartedAt: "2026-11-11T09:00:00Z", LastActivityAt: "2026-11-11T09:12:30Z",
	}, now)
	if want := "● 3f2a1b2c-999  claude / opus-5 · high"; row.title != want {
		t.Errorf("title = %q, want %q", row.title, want)
	}
	if want := "nrflo · ⎇ main · 12m30s · 2h ago · context 40% · t0-decider"; row.detail != want {
		t.Errorf("detail = %q, want %q", row.detail, want)
	}
	if !isResumeRow(row) {
		t.Error("live row must be closable")
	}

	closed := sessionRow(types.ConsoleSessionOption{
		SessionID: "aaaa", Engine: "codex", ProjectID: "nrflo", StartedAt: "2026-11-01T09:00:00Z",
	}, now)
	if want := "nrflo · 0s · 10d ago · closed · resume revives"; closed.detail != want || closed.title[:3] != "○" {
		t.Errorf("closed row = %q / %q", closed.title, closed.detail)
	}
	if isResumeRow(closed) {
		t.Error("closed row must not be closable")
	}
}

func TestLastSessionsItem_EmptyAndSummary(t *testing.T) {
	t.Parallel()
	if lastSessionsItem(nil, time.Now()) != nil {
		t.Error("no sessions must add no branch")
	}
	items := lastSessionsItem([]types.ConsoleSessionOption{{SessionID: "a", Live: true}, {SessionID: "b"}}, time.Now())
	if br := items[0].(selectionItem); br.detail != "2 recent · 1 live" || len(br.children) != 2 {
		t.Errorf("branch = %+v", br)
	}
}
