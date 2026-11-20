package service

import (
	"database/sql"
	"fmt"
	"os/user"
	"strings"
	"time"

	"be/internal/clock"
	"be/internal/db"
	"be/internal/id"
	"be/internal/model"
	"be/internal/repo"
	"be/internal/types"
)

// TicketService handles ticket business logic
type TicketService struct {
	clock clock.Clock
	pool  *db.Pool
}

// NewTicketService creates a new ticket service
func NewTicketService(pool *db.Pool, clk clock.Clock) *TicketService {
	return &TicketService{pool: pool, clock: clk}
}

// Create creates a new ticket
func (s *TicketService) Create(projectID string, req *types.TicketCreateRequest) (*model.Ticket, error) {
	// Verify project exists
	var projectExists bool
	err := s.pool.QueryRow("SELECT EXISTS(SELECT 1 FROM projects WHERE LOWER(id) = LOWER(?))", projectID).Scan(&projectExists)
	if err != nil {
		return nil, fmt.Errorf("failed to check project: %w", err)
	}
	if !projectExists {
		return nil, fmt.Errorf("project not found: %s", projectID)
	}

	// Use provided ID or generate one
	var ticketID string
	if req.ID != "" {
		ticketID = strings.ToLower(req.ID)
	} else {
		gen := id.New(strings.ToUpper(projectID))
		var err error
		ticketID, err = gen.Generate()
		if err != nil {
			return nil, fmt.Errorf("failed to generate ID: %w", err)
		}
	}

	username := req.CreatedBy
	if username == "" {
		currentUser, err := user.Current()
		if err != nil {
			return nil, fmt.Errorf("failed to get current user: %w", err)
		}
		username = currentUser.Username
	}

	issueType := req.Type
	if issueType == "" {
		issueType = string(model.IssueTypeTask)
	}
	priority := req.Priority
	if priority == 0 {
		priority = 2
	}
	if err := validateTicketFields(nil, &issueType, &priority); err != nil {
		return nil, err
	}
	if err := s.validateParent(projectID, ticketID, req.ParentTicketID, false); err != nil {
		return nil, err
	}

	ticket := &model.Ticket{
		ID:        ticketID,
		ProjectID: projectID,
		Title:     req.Title,
		Status:    model.StatusOpen,
		Priority:  priority,
		IssueType: model.IssueType(issueType),
		CreatedBy: username,
	}

	if req.Description != "" {
		ticket.Description = sql.NullString{String: req.Description, Valid: true}
	}
	if parent := strings.ToLower(strings.TrimSpace(req.ParentTicketID)); parent != "" {
		ticket.ParentTicketID = sql.NullString{String: parent, Valid: true}
	}

	if err := repo.NewTicketRepo(s.pool, s.clock).Create(ticket); err != nil {
		return nil, fmt.Errorf("failed to create ticket: %w", err)
	}
	return ticket, nil
}

// Get retrieves a ticket by ID
func (s *TicketService) Get(projectID, ticketID string) (*model.Ticket, error) {
	return repo.NewTicketRepo(s.pool, s.clock).Get(projectID, ticketID)
}

// Update updates a ticket
func (s *TicketService) Update(projectID, ticketID string, req *types.TicketUpdateRequest) error {
	current, err := s.Get(projectID, ticketID)
	if err != nil {
		return err
	}
	if err := validateTicketFields(req.Status, req.Type, req.Priority); err != nil {
		return err
	}
	if req.ParentTicketID != nil {
		parent := strings.TrimSpace(*req.ParentTicketID)
		if parent != "" && !strings.EqualFold(parent, current.ParentTicketID.String) {
			if err := s.validateParent(projectID, ticketID, parent, true); err != nil {
				return err
			}
		}
	}
	return repo.NewTicketRepo(s.pool, s.clock).Update(projectID, ticketID, &repo.UpdateFields{
		Title:          req.Title,
		Description:    req.Description,
		Status:         req.Status,
		Priority:       req.Priority,
		IssueType:      req.Type,
		ParentTicketID: req.ParentTicketID,
	})
}

// ValidateRunnable checks that a ticket can have a workflow run on it.
// Returns an error if the ticket is blocked by open dependencies.
func (s *TicketService) ValidateRunnable(projectID, ticketID string) error {
	if _, err := s.Get(projectID, ticketID); err != nil {
		return err
	}
	blockers, err := s.getOpenBlockers(projectID, ticketID)
	if err != nil {
		return fmt.Errorf("failed to check blockers: %w", err)
	}
	if len(blockers) > 0 {
		return fmt.Errorf("cannot run workflow on blocked ticket — blocked by: %s", strings.Join(blockers, ", "))
	}
	return nil
}

// SetInProgress sets a ticket's status to in_progress, but only if currently open.
func (s *TicketService) SetInProgress(projectID, ticketID string) error {
	now := s.clock.Now().UTC().Format(time.RFC3339Nano)
	_, err := s.pool.Exec(`
		UPDATE tickets SET status = ?, updated_at = ?
		WHERE LOWER(project_id) = LOWER(?) AND LOWER(id) = LOWER(?) AND status = ?`,
		model.StatusInProgress, now, projectID, ticketID, model.StatusOpen)
	return err
}

// TryCloseParentEpic checks if the closed ticket's parent epic has no remaining
// open children and closes it if so. Returns the epic ticket if it was closed, nil otherwise.
func (s *TicketService) TryCloseParentEpic(projectID, ticketID string) (*model.Ticket, error) {
	child, err := s.Get(projectID, ticketID)
	if err != nil {
		return nil, err
	}
	if !child.ParentTicketID.Valid {
		return nil, nil
	}
	parentID := child.ParentTicketID

	// Check parent is an epic and not already closed
	parent, err := s.Get(projectID, parentID.String)
	if err != nil {
		return nil, err
	}
	if parent.IssueType != model.IssueTypeEpic || parent.Status == model.StatusClosed {
		return nil, nil
	}

	// Count open children
	var openCount int
	err = s.pool.QueryRow(
		`SELECT COUNT(*) FROM tickets WHERE LOWER(parent_ticket_id) = LOWER(?) AND status != ?`,
		parentID.String, string(model.StatusClosed),
	).Scan(&openCount)
	if err != nil {
		return nil, err
	}
	if openCount > 0 {
		return nil, nil
	}

	// All children closed — close the epic
	if err := s.Close(projectID, parentID.String, "All child tickets closed"); err != nil {
		return nil, err
	}
	return s.Get(projectID, parentID.String)
}

// Close closes a ticket
func (s *TicketService) Close(projectID, ticketID string, reason string) error {
	now := s.clock.Now().UTC().Format(time.RFC3339Nano)

	var closeReason interface{}
	if reason != "" {
		closeReason = reason
	}

	result, err := s.pool.Exec(`
		UPDATE tickets SET status = 'closed', closed_at = ?, close_reason = ?, updated_at = ?
		WHERE LOWER(project_id) = LOWER(?) AND LOWER(id) = LOWER(?)`,
		now, closeReason, now, projectID, ticketID)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("ticket not found: %s", ticketID)
	}
	return nil
}

// Reopen reopens a ticket by setting status back to open and clearing close metadata.
func (s *TicketService) Reopen(projectID, ticketID string) error {
	now := s.clock.Now().UTC().Format(time.RFC3339Nano)
	result, err := s.pool.Exec(`
		UPDATE tickets SET status = 'open', closed_at = NULL, close_reason = NULL, updated_at = ?
		WHERE LOWER(project_id) = LOWER(?) AND LOWER(id) = LOWER(?)`,
		now, projectID, ticketID)
	if err != nil {
		return err
	}
	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("ticket not found: %s", ticketID)
	}
	return nil
}

// Delete deletes a ticket
func (s *TicketService) Delete(projectID, ticketID string) error {
	result, err := s.pool.Exec("DELETE FROM tickets WHERE LOWER(project_id) = LOWER(?) AND LOWER(id) = LOWER(?)", projectID, ticketID)
	if err != nil {
		return err
	}

	rowsAffected, _ := result.RowsAffected()
	if rowsAffected == 0 {
		return fmt.Errorf("ticket not found: %s", ticketID)
	}
	return nil
}
