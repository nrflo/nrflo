package service

import (
	"errors"
	"sort"
	"strings"

	"be/internal/model"
)

const (
	DefaultProjectWorkflowLimit = 20
	MaxProjectWorkflowLimit     = 100
)

// ErrInvalidCursor is returned when a `before` cursor does not name a visible
// project-scoped instance of the requested project.
var ErrInvalidCursor = errors.New("invalid before cursor")

// ErrInstanceNotInProject is returned when an instance is missing from the
// project's visible project-scoped instances.
var ErrInstanceNotInProject = errors.New("workflow instance not found in project")

// ProjectWorkflowWindowQuery selects a window of a project's workflow history.
type ProjectWorkflowWindowQuery struct {
	Limit      int
	Before     string
	InstanceID string
}

// ProjectWorkflowWindow is the resolved window, newest first.
type ProjectWorkflowWindow struct {
	Instances  []*model.WorkflowInstance
	Names      []string
	HasMore    bool
	NextBefore string
}

// ProjectWorkflowStates is a window plus summary states keyed by instance id.
type ProjectWorkflowStates struct {
	ProjectWorkflowWindow
	States map[string]map[string]interface{}
}

// GetVisibleProjectInstance loads an instance and verifies it is a visible
// project-scoped instance of projectID.
func (s *WorkflowService) GetVisibleProjectInstance(projectID, id string) (*model.WorkflowInstance, error) {
	wi, err := s.wfiRepo.Get(id)
	if err != nil || !strings.EqualFold(wi.ProjectID, projectID) ||
		wi.ScopeType != "project" || IsHiddenWorkflowName(wi.WorkflowID) {
		return nil, ErrInstanceNotInProject
	}
	return wi, nil
}

// ResolveProjectWorkflowWindow returns all non-terminal instances plus the
// newest `limit` terminal ones (and the pinned instance), or — with a `before`
// cursor — only the next page of older terminal instances.
func (s *WorkflowService) ResolveProjectWorkflowWindow(projectID string, q ProjectWorkflowWindowQuery) (*ProjectWorkflowWindow, error) {
	limit := q.Limit
	if limit < 1 {
		limit = DefaultProjectWorkflowLimit
	}
	if limit > MaxProjectWorkflowLimit {
		limit = MaxProjectWorkflowLimit
	}

	var cursor *model.WorkflowInstance
	if q.Before != "" {
		c, err := s.GetVisibleProjectInstance(projectID, q.Before)
		if err != nil {
			return nil, ErrInvalidCursor
		}
		cursor = c
	}

	terminal, err := s.wfiRepo.ListTerminalByProjectScopeBefore(projectID, cursor, limit+1)
	if err != nil {
		return nil, err
	}
	win := &ProjectWorkflowWindow{}
	if len(terminal) > limit {
		terminal = terminal[:limit]
		win.HasMore = true
		win.NextBefore = terminal[limit-1].ID
	}
	instances := terminal

	if cursor == nil {
		active, err := s.wfiRepo.ListNonTerminalByProjectScope(projectID)
		if err != nil {
			return nil, err
		}
		instances = append(instances, active...)
		if q.InstanceID != "" {
			present := false
			for _, wi := range instances {
				if wi.ID == q.InstanceID {
					present = true
					break
				}
			}
			if !present {
				if pinned, err := s.GetVisibleProjectInstance(projectID, q.InstanceID); err == nil {
					instances = append(instances, pinned)
				}
			}
		}
	}

	sort.SliceStable(instances, func(i, j int) bool {
		if !instances[i].CreatedAt.Equal(instances[j].CreatedAt) {
			return instances[i].CreatedAt.After(instances[j].CreatedAt)
		}
		return instances[i].ID > instances[j].ID
	})
	win.Instances = instances

	names, err := s.wfiRepo.ListVisibleWorkflowNamesByProjectScope(projectID)
	if err != nil {
		return nil, err
	}
	win.Names = names
	return win, nil
}

// ListProjectWorkflowStates resolves the window and builds a summary state
// (no findings) per instance with one shared lookup cache.
func (s *WorkflowService) ListProjectWorkflowStates(projectID string, q ProjectWorkflowWindowQuery) (*ProjectWorkflowStates, error) {
	win, err := s.ResolveProjectWorkflowWindow(projectID, q)
	if err != nil {
		return nil, err
	}
	cache := newV4StateCache(s)
	states := make(map[string]map[string]interface{}, len(win.Instances))
	for _, wi := range win.Instances {
		states[wi.ID] = s.buildV4StateSummary(wi, cache)
	}
	return &ProjectWorkflowStates{ProjectWorkflowWindow: *win, States: states}, nil
}
