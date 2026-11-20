package service

import "strings"

type defEntry struct {
	def *WorkflowDef
	err error
}

type policyEntry struct {
	policies map[int]string
	err      error
}

// v4StateCache memoizes per-workflow lookups across the instances of a single
// request. Cached values are shared: callers must not mutate them.
type v4StateCache struct {
	s          *WorkflowService
	defs       map[string]defEntry
	policies   map[string]policyEntry
	ctxLengths map[string]modelContextLengths
}

func newV4StateCache(s *WorkflowService) *v4StateCache {
	return &v4StateCache{
		s:        s,
		defs:     make(map[string]defEntry),
		policies: make(map[string]policyEntry),
	}
}

func v4CacheKey(projectID, workflowID string) string {
	return strings.ToLower(projectID) + "/" + strings.ToLower(workflowID)
}

func (c *v4StateCache) workflowDef(projectID, workflowID string) (*WorkflowDef, error) {
	k := v4CacheKey(projectID, workflowID)
	if e, ok := c.defs[k]; ok {
		return e.def, e.err
	}
	def, err := c.s.GetWorkflowDef(projectID, workflowID)
	c.defs[k] = defEntry{def, err}
	return def, err
}

func (c *v4StateCache) layerPolicies(projectID, workflowID string) (map[int]string, error) {
	k := v4CacheKey(projectID, workflowID)
	if e, ok := c.policies[k]; ok {
		return e.policies, e.err
	}
	p, err := NewWorkflowLayerPolicyService(c.s.pool, c.s.clock).GetLayerPolicies(projectID, workflowID)
	c.policies[k] = policyEntry{p, err}
	return p, err
}

func (c *v4StateCache) contextLengths() map[string]modelContextLengths {
	if c.ctxLengths == nil {
		c.ctxLengths = c.s.loadModelContextLengths()
	}
	return c.ctxLengths
}
