package ws

// Event type constants

const (
	// Global event types (sent to all clients regardless of subscription)
	EventGlobalRunningAgents   = "global.running_agents"
	EventProjectEnvVarsUpdated = "project.env_vars_updated"
	EventServiceTokensUpdated  = "service_tokens.updated"

	// Spec import event types
	EventSpecImportStarted = "spec_import.started"
	EventSpecImportReady   = "spec_import.ready"
	EventSpecImportFailed  = "spec_import.failed"

	// SpecImportWorkflowID is the well-known workflow definition ID used to
	// run the spec-normalizer agent. Defined here so packages that should not
	// depend on `api` (e.g. orchestrator) can still recognize the workflow.
	SpecImportWorkflowID = "__spec_import__"
)
