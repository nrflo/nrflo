package consoleui

import (
	"time"

	"charm.land/lipgloss/v2"

	"be/internal/types"
)

// flowToolLine renders a running node's newest tool call: highlighted with
// its live elapsed time while in flight, muted with "done Ns ago" once it
// returned (the agent is between tools). "" without a parseable span.
func flowToolLine(tool *types.SessionFlowTool, now time.Time) string {
	if tool == nil || tool.Label == "" {
		return ""
	}
	start, err := time.Parse(time.RFC3339Nano, tool.StartedAt)
	if err != nil {
		return ""
	}
	if tool.EndedAt == "" {
		return lipgloss.NewStyle().Foreground(warn).Render("⚙ "+tool.Label) +
			mutedStyle.Render(" · "+compactDuration(now.Sub(start)))
	}
	end, err := time.Parse(time.RFC3339Nano, tool.EndedAt)
	if err != nil {
		return mutedStyle.Render("✓ " + tool.Label)
	}
	return mutedStyle.Render("✓ " + tool.Label + " · " + compactDuration(end.Sub(start)) +
		" · done " + compactDuration(now.Sub(end)) + " ago")
}
