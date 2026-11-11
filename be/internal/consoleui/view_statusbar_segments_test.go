package consoleui

import (
	"strings"
	"testing"
)

// TestStatusBar_ConnectionAndProject verifies statusBar() reflects the
// connection state and always shows the project id.
func TestStatusBar_ConnectionAndProject(t *testing.T) {
	t.Run("offline", func(t *testing.T) {
		m := &model{detail: ChatDetail{Engine: "codex", ProjectID: "p1"}, connected: false}
		if got := m.statusBar(); !strings.Contains(got, "○") || !strings.Contains(got, "p1") {
			t.Errorf("statusBar() = %q, want ○ + project id p1", got)
		}
	})
	t.Run("connected", func(t *testing.T) {
		m := &model{detail: ChatDetail{Engine: "codex", ProjectID: "p1"}, connected: true}
		if got := m.statusBar(); !strings.Contains(got, "●") || strings.Contains(got, "○") {
			t.Errorf("statusBar() = %q, want ● without ○", got)
		}
	})
}

// TestStatusBar_AlwaysList verifies statusBar() surfaces the always-allowed
// tool list only when SessionApprovals is non-empty.
func TestStatusBar_AlwaysList(t *testing.T) {
	t.Run("present", func(t *testing.T) {
		m := &model{detail: ChatDetail{Engine: "codex", ProjectID: "p1", SessionApprovals: []string{"bash", "read"}}}
		got := m.statusBar()
		if !strings.Contains(got, "always:bash,read") {
			t.Errorf("statusBar() = %q, want always:bash,read", got)
		}
	})
	t.Run("absent", func(t *testing.T) {
		m := &model{detail: ChatDetail{Engine: "codex", ProjectID: "p1"}}
		if got := m.statusBar(); strings.Contains(got, "always:") {
			t.Errorf("statusBar() = %q, want no always-list segment", got)
		}
	})
}
