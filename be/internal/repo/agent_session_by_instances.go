package repo

import (
	"strings"

	"be/internal/model"
)

// GetByWorkflowInstanceIDs retrieves project-scoped workflow-agent sessions
// belonging to the given workflow instances, newest first.
func (r *AgentSessionRepo) GetByWorkflowInstanceIDs(projectID string, ids []string, phase string) ([]*model.AgentSession, error) {
	if len(ids) == 0 {
		return []*model.AgentSession{}, nil
	}
	ph := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	query := `SELECT ` + sessionCols + ` FROM agent_sessions
		WHERE LOWER(project_id) = LOWER(?) AND (ticket_id = '' OR ticket_id IS NULL)
		AND kind = '` + model.AgentSessionKindWorkflowAgent + `'
		AND workflow_instance_id IN (` + ph + `)`
	args := []interface{}{projectID}
	for _, id := range ids {
		args = append(args, id)
	}
	if phase != "" {
		query += " AND phase = ?"
		args = append(args, phase)
	}
	query += " ORDER BY created_at DESC"

	rows, err := r.db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	sessions := []*model.AgentSession{}
	for rows.Next() {
		s, err := scanSession(rows)
		if err != nil {
			return nil, err
		}
		sessions = append(sessions, s)
	}
	return sessions, rows.Err()
}
