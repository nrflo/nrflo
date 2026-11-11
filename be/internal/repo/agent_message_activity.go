package repo

import (
	"database/sql"
	"encoding/json"
)

// ToolActivity is a session's most recent tool span: the invoke row's
// content, its start (row created_at), and ended_at once the tool returned
// ("" while it is still running).
type ToolActivity struct {
	Content   string
	StartedAt string
	EndedAt   string
}

// LastToolBySessionIDs returns each session's newest tool-invoke row (one
// carrying a tool_use_id), keyed by session id. Sessions with no such row
// are absent. Each lookup walks idx_agent_messages_session backwards.
func (r *AgentMessageRepo) LastToolBySessionIDs(sessionIDs []string) (map[string]ToolActivity, error) {
	out := map[string]ToolActivity{}
	if len(sessionIDs) == 0 {
		return out, nil
	}
	idsJSON, err := json.Marshal(sessionIDs)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.Query(`
		SELECT m.session_id, m.content, m.created_at, json_extract(m.payload, '$.ended_at')
		FROM agent_messages m
		WHERE m.id IN (
			SELECT (SELECT id FROM agent_messages
				WHERE session_id = s.value AND payload IS NOT NULL
				  AND json_extract(payload, '$.tool_use_id') IS NOT NULL
				ORDER BY seq DESC LIMIT 1)
			FROM json_each(?) s
		)`, string(idsJSON))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var sid string
		var a ToolActivity
		var ended sql.NullString
		if err := rows.Scan(&sid, &a.Content, &a.StartedAt, &ended); err != nil {
			return nil, err
		}
		a.EndedAt = ended.String
		out[sid] = a
	}
	return out, rows.Err()
}
