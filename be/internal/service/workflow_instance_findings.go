package service

import (
	"encoding/json"
	"strings"

	"be/internal/model"
)

// InstanceFindings is the lazily-fetched findings payload of one workflow instance.
type InstanceFindings struct {
	Findings         map[string]interface{}
	WorkflowFindings map[string]interface{}
}

// filterWorkflowFindings parses own workflow-instance findings, dropping
// internal keys that start with "_". Returns nil when nothing remains.
func filterWorkflowFindings(raw map[string]json.RawMessage) map[string]interface{} {
	filtered := make(map[string]interface{})
	for k, v := range raw {
		if strings.HasPrefix(k, "_") {
			continue
		}
		var parsed interface{}
		json.Unmarshal(v, &parsed) //nolint:errcheck
		filtered[k] = parsed
	}
	if len(filtered) == 0 {
		return nil
	}
	return filtered
}

// BuildInstanceFindings returns the combined per-session findings and the
// filtered workflow-level findings of one instance.
func (s *WorkflowService) BuildInstanceFindings(wi *model.WorkflowInstance) InstanceFindings {
	out := InstanceFindings{Findings: s.BuildCombinedFindings(wi)}
	wfRaw, _ := s.findingRepo.GetOwn("workflow_instance", wi.ID)
	out.WorkflowFindings = filterWorkflowFindings(wfRaw)
	return out
}
