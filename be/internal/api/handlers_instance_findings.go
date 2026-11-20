package api

import (
	"net/http"

	"be/internal/repo"
	"be/internal/service"
)

// handleGetInstanceFindings returns combined session findings and workflow-level
// findings for one workflow instance.
// GET /api/v1/workflow-instances/{iid}/findings
func (s *Server) handleGetInstanceFindings(w http.ResponseWriter, r *http.Request) {
	iid := r.PathValue("iid")
	if iid == "" {
		writeError(w, http.StatusBadRequest, "workflow instance ID required")
		return
	}

	wi, err := repo.NewWorkflowInstanceRepo(s.pool, s.clock).Get(iid)
	if err != nil {
		writeError(w, http.StatusNotFound, "workflow instance not found")
		return
	}

	if _, err := repo.NewProjectRepo(s.pool, s.clock).Get(wi.ProjectID); err != nil {
		writeError(w, http.StatusForbidden, "access denied")
		return
	}

	f := service.NewWorkflowService(s.pool, s.clock).BuildInstanceFindings(wi)
	wf := f.WorkflowFindings
	if wf == nil {
		wf = map[string]interface{}{}
	}
	writeJSON(w, http.StatusOK, map[string]interface{}{
		"workflow_instance_id": iid,
		"findings":             f.Findings,
		"workflow_findings":    wf,
	})
}
