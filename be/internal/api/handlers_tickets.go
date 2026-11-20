package api

import (
	"encoding/json"
	"math"
	"net/http"
	"strconv"
	"strings"

	"be/internal/model"
	"be/internal/repo"
	"be/internal/service"
	"be/internal/types"
	"be/internal/ws"
)

// handleListTickets returns tickets with optional filters
func (s *Server) handleListTickets(w http.ResponseWriter, r *http.Request) {
	ticketRepo := s.ticketRepo()

	projectID := getProjectID(r)
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project is required (use X-Project header or ?project= query param)")
		return
	}

	status := r.URL.Query().Get("status")
	filter := &repo.ListFilter{
		ProjectID: projectID,
		Status:    status,
		IssueType: r.URL.Query().Get("type"),
		SortBy:    r.URL.Query().Get("sort_by"),
		SortOrder: r.URL.Query().Get("sort_order"),
	}
	if status == "blocked" {
		filter.BlockedOnly = true
		filter.Status = ""
	}

	// Parse pagination params
	filter.Page = 1
	if v := r.URL.Query().Get("page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			filter.Page = p
		}
	}
	filter.PerPage = 30
	if v := r.URL.Query().Get("per_page"); v != "" {
		if p, err := strconv.Atoi(v); err == nil && p > 0 {
			if p > 100 {
				p = 100
			}
			filter.PerPage = p
		}
	}

	result, err := ticketRepo.ListWithBlockedInfo(filter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if result.Tickets == nil {
		result.Tickets = []*repo.PendingTicket{}
	}

	// Enrich with workflow progress (derived from agent_sessions + workflow definition)
	wfiRepo := repo.NewWorkflowInstanceRepo(s.pool, s.clock)
	instances, err := wfiRepo.ListActiveByProject(projectID)
	if err == nil {
		wfService := service.NewWorkflowService(s.pool, s.clock)
		progress := wfService.DeriveWorkflowProgress(instances)
		repo.AttachWorkflowProgress(result.Tickets, progress)
	}

	totalPages := int(math.Ceil(float64(result.TotalCount) / float64(result.PerPage)))

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"tickets":     result.Tickets,
		"total_count": result.TotalCount,
		"page":        result.Page,
		"per_page":    result.PerPage,
		"total_pages": totalPages,
	})
}

// CreateTicketRequest represents the request body for creating a ticket
type CreateTicketRequest struct {
	ID             string `json:"id"`
	Title          string `json:"title"`
	Description    string `json:"description,omitempty"`
	Priority       int    `json:"priority,omitempty"`
	IssueType      string `json:"issue_type,omitempty"`
	CreatedBy      string `json:"created_by"`
	ParentTicketID string `json:"parent_ticket_id,omitempty"`
}

// handleCreateTicket creates a new ticket
func (s *Server) handleCreateTicket(w http.ResponseWriter, r *http.Request) {
	projectID := getProjectID(r)
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project is required (use X-Project header or ?project= query param)")
		return
	}

	var req CreateTicketRequest
	if err := readJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid request body")
		return
	}

	if req.Title == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}
	if req.CreatedBy == "" {
		writeError(w, http.StatusBadRequest, "created_by is required")
		return
	}

	ticketSvc := s.ticketService()
	ticket, err := ticketSvc.Create(projectID, &types.TicketCreateRequest{
		ID:             req.ID,
		Title:          req.Title,
		Description:    req.Description,
		Type:           req.IssueType,
		Priority:       req.Priority,
		ParentTicketID: req.ParentTicketID,
		CreatedBy:      req.CreatedBy,
	})
	if err != nil {
		writeTicketError(w, err)
		return
	}
	ticketID := ticket.ID

	created, err := ticketSvc.Get(projectID, ticketID)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, created)

	if s.wsHub != nil {
		event := ws.NewEvent(ws.EventTicketUpdated, projectID, ticketID, "", map[string]interface{}{
			"status": string(model.StatusOpen),
			"action": "created",
		})
		s.wsHub.Broadcast(event)
	}
}

// handleGetTicket returns a single ticket by ID
func (s *Server) handleGetTicket(w http.ResponseWriter, r *http.Request) {
	ticketRepo := s.ticketRepo()
	depRepo := s.depRepo()

	projectID := getProjectID(r)
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project is required")
		return
	}

	id := extractID(r)
	ticket, err := ticketRepo.Get(projectID, id)
	if err != nil {
		writeError(w, http.StatusNotFound, err.Error())
		return
	}

	// Get dependencies
	blockers, err := depRepo.GetBlockers(projectID, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	blocked, err := depRepo.GetBlocked(projectID, id)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Fetch children for epic tickets
	var children []*model.Ticket
	if ticket.IssueType == model.IssueTypeEpic {
		children, err = ticketRepo.ListByParent(projectID, id)
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
	}

	// Fetch parent ticket and siblings when ticket has a parent
	var parentTicket *model.Ticket
	var siblings []*model.Ticket
	if ticket.ParentTicketID.Valid {
		parent, err := ticketRepo.Get(projectID, ticket.ParentTicketID.String)
		if err == nil {
			parentTicket = parent
		}

		allSiblings, err := ticketRepo.ListByParent(projectID, ticket.ParentTicketID.String)
		if err == nil {
			// Filter out current ticket from siblings
			for _, s := range allSiblings {
				if !strings.EqualFold(s.ID, id) {
					siblings = append(siblings, s)
				}
			}
		}
	}

	// Build response by merging ticket JSON with dependency/children fields.
	// Cannot use struct embedding because model.Ticket has a custom MarshalJSON
	// that would shadow the outer struct's fields.
	ticketJSON, err := json.Marshal(ticket)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	var response map[string]interface{}
	_ = json.Unmarshal(ticketJSON, &response)

	if blockers == nil {
		blockers = []*model.Dependency{}
	}
	if blocked == nil {
		blocked = []*model.Dependency{}
	}
	if children == nil {
		children = []*model.Ticket{}
	}
	if siblings == nil {
		siblings = []*model.Ticket{}
	}

	response["blockers"] = blockers
	response["blocks"] = blocked
	response["children"] = children
	response["parent_ticket"] = parentTicket
	response["siblings"] = siblings

	writeJSON(w, http.StatusOK, response)
}
