package repo

import (
	"database/sql"
	"encoding/json"
	"time"

	"be/internal/model"
)

// ConsoleChatExtras is per-chat metadata beyond the session row: start-time
// git branch and reasoning-effort override, plus the newest message time.
type ConsoleChatExtras struct {
	Branch         string
	Effort         string
	LastActivityAt string
}

// SetConsoleStart records a console_chat's start-time branch and effort.
func (r *AgentSessionRepo) SetConsoleStart(id, branch, effort string) error {
	_, err := r.db.Exec(`UPDATE agent_sessions SET console_branch = ?, console_effort = ? WHERE id = ? AND kind = ?`,
		branch, effort, id, model.AgentSessionKindConsoleChat)
	return err
}

// ConsoleChatExtrasByIDs returns branch/effort/last-activity for console_chat ids.
func (r *AgentSessionRepo) ConsoleChatExtrasByIDs(ids []string) (map[string]ConsoleChatExtras, error) {
	out := map[string]ConsoleChatExtras{}
	if len(ids) == 0 {
		return out, nil
	}
	idsJSON, err := json.Marshal(ids)
	if err != nil {
		return nil, err
	}
	rows, err := r.db.Query(`
		SELECT s.id, s.console_branch, s.console_effort,
			(SELECT MAX(m.created_at) FROM agent_messages m WHERE m.session_id = s.id)
		FROM agent_sessions s
		WHERE s.kind = ? AND s.id IN (SELECT value FROM json_each(?))`,
		model.AgentSessionKindConsoleChat, string(idsJSON))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	for rows.Next() {
		var id string
		var e ConsoleChatExtras
		var last sql.NullString
		if err := rows.Scan(&id, &e.Branch, &e.Effort, &last); err != nil {
			return nil, err
		}
		e.LastActivityAt = last.String
		out[id] = e
	}
	return out, rows.Err()
}

// ReopenConsoleChat flips a closed console_chat back to user_interactive under
// a fresh bearer, so a revived engine's bridge can adopt it. Returns whether a
// closed row matched.
func (r *AgentSessionRepo) ReopenConsoleChat(id, token string) (bool, error) {
	now := r.clock.Now().UTC().Format(time.RFC3339Nano)
	res, err := r.db.Exec(`UPDATE agent_sessions
		SET status = ?, result = NULL, ended_at = NULL, spawn_token = ?, updated_at = ?
		WHERE id = ? AND kind = ? AND status != ?`,
		model.AgentSessionUserInteractive, token, now,
		id, model.AgentSessionKindConsoleChat, model.AgentSessionUserInteractive)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
