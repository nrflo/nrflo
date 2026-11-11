package service

import (
	"strings"

	"be/internal/types"
)

// flowToolLabelCap bounds a last-tool label to one compact line.
const flowToolLabelCap = 120

// attachLastTools fills LastTool on running nodes from their newest tool
// span in one batch query. Best-effort: a query error leaves nodes as-is.
func (r sessionFlowRepos) attachLastTools(nodes []types.SessionFlowNode) {
	var ids []string
	for _, n := range nodes {
		if flowNodeLive(n.Status) {
			ids = append(ids, n.SessionID)
		}
	}
	if len(ids) == 0 {
		return
	}
	spans, err := r.messages.LastToolBySessionIDs(ids)
	if err != nil {
		return
	}
	for i := range nodes {
		span, ok := spans[nodes[i].SessionID]
		if !ok || !flowNodeLive(nodes[i].Status) {
			continue
		}
		nodes[i].LastTool = &types.SessionFlowTool{
			Label:     flowToolLabel(span.Content),
			StartedAt: span.StartedAt,
			EndedAt:   span.EndedAt,
		}
	}
}

func flowNodeLive(status string) bool {
	return status == "running" || status == "user_interactive"
}

// flowToolLabel keeps the invoke row's first line, capped.
func flowToolLabel(content string) string {
	if i := strings.IndexByte(content, '\n'); i >= 0 {
		content = content[:i]
	}
	content = strings.TrimSpace(content)
	if r := []rune(content); len(r) > flowToolLabelCap {
		content = string(r[:flowToolLabelCap-1]) + "…"
	}
	return content
}
