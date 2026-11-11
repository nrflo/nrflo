package consoleui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"be/internal/types"
)

var ctrlC = tea.KeyPressMsg{Code: 'c', Mod: tea.ModCtrl}

func isQuit(cmd tea.Cmd) bool {
	if cmd == nil {
		return false
	}
	_, ok := cmd().(tea.QuitMsg)
	return ok
}

func TestCtrlC_IdleNeedsSecondPress(t *testing.T) {
	m := anchorTestModel(t, 80, 24)
	if ctrlC.Keystroke() != "ctrl+c" {
		t.Fatalf("keystroke = %q", ctrlC.Keystroke())
	}
	cmd, _ := m.handleKey(ctrlC)
	if !m.quitArmed || m.notice != quitConfirmNotice || cmd == nil {
		t.Fatalf("first press must arm: armed=%v notice=%q", m.quitArmed, m.notice)
	}
	cmd, _ = m.handleKey(ctrlC)
	if !isQuit(cmd) {
		t.Fatal("second press must quit")
	}
}

func TestCtrlC_ArmClearedByOtherKeyAndExpiry(t *testing.T) {
	m := anchorTestModel(t, 80, 24)
	m.handleKey(ctrlC)
	m.handleKey(tea.KeyPressMsg{Code: 'a', Text: "a"})
	if m.quitArmed {
		t.Fatal("another key must disarm")
	}
	m.handleKey(ctrlC)
	m.applyQuitDisarm(quitDisarmMsg{gen: m.quitGen - 1})
	if !m.quitArmed {
		t.Fatal("stale disarm tick must be ignored")
	}
	m.applyQuitDisarm(quitDisarmMsg{gen: m.quitGen})
	if m.quitArmed || m.notice != "" {
		t.Fatalf("expiry must disarm: armed=%v notice=%q", m.quitArmed, m.notice)
	}
}

func TestExitSummary(t *testing.T) {
	detail := ChatDetail{SessionID: "abc-123", Engine: "claude", Model: "opus"}
	stats := &types.SessionStatsResponse{SelfTokens: 1200, SubtreeTokens: 5000, SubtreeCostUSD: 1.5, SubtreeCacheHitPct: 80,
		ToolCalls: []types.ToolCallDistributionEntry{{Success: 3, Error: 1}}}
	got := exitSummary(detail, stats, 90*time.Second)
	for _, want := range []string{"session abc-123 · claude/opus", "cache 80%", "~$1.50", "4 tool calls", "resume: nrflo_server console --resume abc-123"} {
		if !strings.Contains(got, want) {
			t.Errorf("summary missing %q:\n%s", want, got)
		}
	}
	if bare := exitSummary(detail, nil, time.Second); strings.Contains(bare, "tokens") || !strings.Contains(bare, "--resume abc-123") {
		t.Errorf("stats-less summary = %q", bare)
	}
}
