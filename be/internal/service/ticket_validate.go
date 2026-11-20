package service

import (
	"database/sql"
	"errors"
	"fmt"
	"strings"
)

func validateTicketFields(status, issueType *string, priority *int) error {
	if status != nil {
		switch *status {
		case "open", "in_progress", "closed":
		default:
			return validationErrorf("invalid status: must be open, in_progress, or closed")
		}
	}
	if issueType != nil {
		switch *issueType {
		case "bug", "feature", "task", "epic":
		default:
			return validationErrorf("invalid type: must be bug, feature, task, or epic")
		}
	}
	if priority != nil && (*priority < 1 || *priority > 4) {
		return validationErrorf("invalid priority: must be 1..4")
	}
	return nil
}

// validateParent checks that parentID exists in the project, is not the ticket
// itself and, when walkCycle is set, that no ancestor chain leads back to ticketID.
// An empty parentID (clear) is always valid.
func (s *TicketService) validateParent(projectID, ticketID, parentID string, walkCycle bool) error {
	parentID = strings.ToLower(strings.TrimSpace(parentID))
	if parentID == "" {
		return nil
	}
	if strings.EqualFold(parentID, ticketID) {
		return validationErrorf("ticket cannot be its own parent")
	}

	next, found, err := s.parentOf(projectID, parentID)
	if err != nil {
		return err
	}
	if !found {
		return validationErrorf("parent ticket %q does not exist in project %q", parentID, projectID)
	}
	if !walkCycle {
		return nil
	}

	visited := map[string]bool{parentID: true}
	for next != "" {
		cur := strings.ToLower(next)
		if strings.EqualFold(cur, ticketID) {
			return validationErrorf("setting parent %q would create a cycle", parentID)
		}
		if visited[cur] {
			return nil
		}
		visited[cur] = true
		next, found, err = s.parentOf(projectID, cur)
		if err != nil {
			return err
		}
		if !found {
			return nil
		}
	}
	return nil
}

// parentOf returns the parent_ticket_id of a ticket in the project and whether the ticket exists.
func (s *TicketService) parentOf(projectID, ticketID string) (string, bool, error) {
	var parent sql.NullString
	err := s.pool.QueryRow(
		`SELECT parent_ticket_id FROM tickets WHERE LOWER(project_id) = LOWER(?) AND LOWER(id) = LOWER(?)`,
		projectID, ticketID,
	).Scan(&parent)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, nil
	}
	if err != nil {
		return "", false, fmt.Errorf("failed to check parent ticket: %w", err)
	}
	return parent.String, true, nil
}
