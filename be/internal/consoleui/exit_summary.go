package consoleui

import (
	"fmt"
	"strings"
	"time"

	"be/internal/types"
)

// exitSummary renders the post-exit report: attach duration, token/cost
// rollup and tool-call count when stats loaded, and the resume command.
func exitSummary(detail ChatDetail, stats *types.SessionStatsResponse, elapsed time.Duration) string {
	lines := []string{fmt.Sprintf("session %s · %s/%s · %s", detail.SessionID, detail.Engine, modelOrDefault(detail.Model), compactDuration(elapsed.Round(time.Second)))}
	if stats != nil {
		usage := fmt.Sprintf("tokens %s", compactCount(stats.SubtreeTokens))
		if stats.SubtreeTokens != stats.SelfTokens {
			usage += fmt.Sprintf(" (chat %s)", compactCount(stats.SelfTokens))
		}
		if stats.SubtreeCacheHitPct > 0 {
			usage += fmt.Sprintf(" · cache %.0f%%", stats.SubtreeCacheHitPct)
		}
		usage += fmt.Sprintf(" · ~$%.2f", stats.SubtreeCostUSD)
		calls := 0
		for _, e := range stats.ToolCalls {
			calls += e.Success + e.Error
		}
		usage += fmt.Sprintf(" · %d tool calls", calls)
		lines = append(lines, usage)
	}
	lines = append(lines, "resume: nrflo_server console --resume "+detail.SessionID)
	return strings.Join(lines, "\n") + "\n"
}

func modelOrDefault(model string) string {
	if model == "" {
		return "default"
	}
	return model
}
