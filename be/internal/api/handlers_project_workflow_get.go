package api

import (
	"errors"
	"net/http"
	"strconv"

	"be/internal/model"
	"be/internal/service"
)

func parseWindowQuery(r *http.Request) service.ProjectWorkflowWindowQuery {
	q := r.URL.Query()
	out := service.ProjectWorkflowWindowQuery{
		Limit:      service.DefaultProjectWorkflowLimit,
		Before:     q.Get("before"),
		InstanceID: q.Get("instance_id"),
	}
	if v := q.Get("limit"); v != "" {
		if p, err := strconv.Atoi(v); err == nil {
			out.Limit = min(max(p, 1), service.MaxProjectWorkflowLimit)
		}
	}
	return out
}

// handleGetProjectWorkflow returns a window of project-scoped workflow states
// (summary form, no findings). GET /api/v1/projects/{id}/workflow
func (s *Server) handleGetProjectWorkflow(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project ID required")
		return
	}

	res, err := s.workflowService().ListProjectWorkflowStates(projectID, parseWindowQuery(r))
	if errors.Is(err, service.ErrInvalidCursor) {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if len(res.Names) == 0 {
		writeJSON(w, http.StatusOK, map[string]interface{}{
			"project_id":   projectID,
			"has_workflow": false,
			"state":        emptyWorkflowState(),
			"workflows":    []string{},
		})
		return
	}

	allWorkflows := make(map[string]interface{}, len(res.States))
	for id, st := range res.States {
		allWorkflows[id] = st
	}

	requestedWorkflow := r.URL.Query().Get("workflow")
	var selectedState interface{}
	if q := r.URL.Query().Get("instance_id"); q != "" {
		selectedState = allWorkflows[q]
	}
	if selectedState == nil && requestedWorkflow != "" {
		for _, wi := range res.Instances {
			if wi.WorkflowID == requestedWorkflow {
				selectedState = allWorkflows[wi.ID]
				break
			}
		}
	}
	if selectedState == nil && len(res.Instances) > 0 {
		selectedState = allWorkflows[res.Instances[0].ID]
	}
	if selectedState == nil {
		selectedState = emptyWorkflowState()
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"project_id":       projectID,
		"has_workflow":     true,
		"state":            selectedState,
		"workflows":        res.Names,
		"all_workflows":    allWorkflows,
		"has_more_history": res.HasMore,
		"next_before":      res.NextBefore,
	})
}

// handleGetProjectAgentSessions returns agent sessions of the instances in the
// project workflow window, or of a single `instance_id`.
// GET /api/v1/projects/{id}/agents
func (s *Server) handleGetProjectAgentSessions(w http.ResponseWriter, r *http.Request) {
	projectID := r.PathValue("id")
	if projectID == "" {
		writeError(w, http.StatusBadRequest, "project ID required")
		return
	}

	phase := r.URL.Query().Get("phase")
	svc := s.workflowService()
	q := parseWindowQuery(r)

	var ids []string
	if q.InstanceID != "" {
		if _, err := svc.GetVisibleProjectInstance(projectID, q.InstanceID); err != nil {
			writeError(w, http.StatusNotFound, "workflow instance not found")
			return
		}
		ids = []string{q.InstanceID}
	} else {
		win, err := svc.ResolveProjectWorkflowWindow(projectID, q)
		if errors.Is(err, service.ErrInvalidCursor) {
			writeError(w, http.StatusBadRequest, err.Error())
			return
		}
		if err != nil {
			writeError(w, http.StatusInternalServerError, err.Error())
			return
		}
		ids = make([]string, len(win.Instances))
		for i, wi := range win.Instances {
			ids[i] = wi.ID
		}
	}

	sessions, err := s.agentSessionRepo().GetByWorkflowInstanceIDs(projectID, ids, phase)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	if sessions == nil {
		sessions = []*model.AgentSession{}
	}

	writeJSON(w, http.StatusOK, map[string]interface{}{
		"project_id": projectID,
		"sessions":   sessions,
	})
}
