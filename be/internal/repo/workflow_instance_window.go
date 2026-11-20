package repo

import (
	"strings"
	"time"

	"be/internal/model"
)

const visibleProjectScope = `LOWER(project_id) = LOWER(?) AND scope_type = 'project' AND substr(workflow_id, 1, 1) != '_'`

func terminalStatusSQL() (string, []interface{}) {
	ph := make([]string, len(model.TerminalWorkflowInstanceStatuses))
	args := make([]interface{}, len(model.TerminalWorkflowInstanceStatuses))
	for i, st := range model.TerminalWorkflowInstanceStatuses {
		ph[i] = "?"
		args[i] = string(st)
	}
	return strings.Join(ph, ","), args
}

func (r *WorkflowInstanceRepo) queryWFIs(query string, args ...interface{}) ([]*model.WorkflowInstance, error) {
	rows, err := r.pool.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []*model.WorkflowInstance
	for rows.Next() {
		wi, err := scanWFI(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, wi)
	}
	return out, rows.Err()
}

// ListNonTerminalByProjectScope lists visible project-scoped instances that are
// not completed/failed/project_completed, newest first.
func (r *WorkflowInstanceRepo) ListNonTerminalByProjectScope(projectID string) ([]*model.WorkflowInstance, error) {
	ph, tArgs := terminalStatusSQL()
	args := append([]interface{}{projectID}, tArgs...)
	return r.queryWFIs(`SELECT `+wfiCols+` FROM workflow_instances
		WHERE `+visibleProjectScope+` AND status NOT IN (`+ph+`)
		ORDER BY created_at DESC, id DESC`, args...)
}

// ListTerminalByProjectScopeBefore lists up to limit visible terminal instances
// ordered (created_at DESC, id DESC), strictly older than cursor when non-nil.
func (r *WorkflowInstanceRepo) ListTerminalByProjectScopeBefore(projectID string, cursor *model.WorkflowInstance, limit int) ([]*model.WorkflowInstance, error) {
	ph, tArgs := terminalStatusSQL()
	query := `SELECT ` + wfiCols + ` FROM workflow_instances
		WHERE ` + visibleProjectScope + ` AND status IN (` + ph + `)`
	args := append([]interface{}{projectID}, tArgs...)
	if cursor != nil {
		ts := cursor.CreatedAt.UTC().Format(time.RFC3339Nano)
		query += ` AND (created_at < ? OR (created_at = ? AND id < ?))`
		args = append(args, ts, ts, cursor.ID)
	}
	query += ` ORDER BY created_at DESC, id DESC LIMIT ?`
	args = append(args, limit)
	return r.queryWFIs(query, args...)
}

// ListVisibleWorkflowNamesByProjectScope returns distinct workflow names of
// visible project-scoped instances.
func (r *WorkflowInstanceRepo) ListVisibleWorkflowNamesByProjectScope(projectID string) ([]string, error) {
	rows, err := r.pool.Query(`SELECT DISTINCT workflow_id FROM workflow_instances
		WHERE `+visibleProjectScope+` ORDER BY workflow_id`, projectID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var names []string
	for rows.Next() {
		var n string
		if err := rows.Scan(&n); err != nil {
			return nil, err
		}
		names = append(names, n)
	}
	return names, rows.Err()
}
