import type { AgentSession, WorkflowFindings, WorkflowState } from './workflow'

export interface ProjectWorkflowResponse {
  project_id: string
  has_workflow: boolean
  state: WorkflowState
  workflows?: string[]
  all_workflows?: Record<string, WorkflowState>  // keyed by instance_id; entries carry no findings
  has_more_history: boolean
  next_before?: string | null
}

export interface ProjectAgentSessionsResponse {
  project_id: string
  sessions: AgentSession[]
}

export interface WorkflowInstanceFindingsResponse {
  workflow_instance_id: string
  findings: WorkflowFindings
  workflow_findings?: Record<string, unknown>
}
