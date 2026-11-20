import { apiGet, apiPost, apiDelete } from './client'
import type {
  ProjectWorkflowRunRequest,
  RunWorkflowResponse,
  RestartAgentRequest,
  TakeControlRequest,
  TakeControlResponse,
  ExitInteractiveRequest,
  ResumeSessionRequest,
  ContinueWorkflowRequest,
  FailWorkflowRequest,
} from '@/types/workflow'
import type {
  ProjectWorkflowResponse,
  ProjectAgentSessionsResponse,
  WorkflowInstanceFindingsResponse,
} from '@/types/projectWorkflow'

/** Get one bounded window of project-scoped instances; `before` is the cursor from the previous page */
export async function getProjectWorkflow(
  projectId: string,
  opts?: { before?: string; limit?: number }
): Promise<ProjectWorkflowResponse> {
  const params = new URLSearchParams()
  if (opts?.before) params.set('before', opts.before)
  if (opts?.limit) params.set('limit', String(opts.limit))
  const qs = params.toString()
  return apiGet<ProjectWorkflowResponse>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/workflow${qs ? `?${qs}` : ''}`
  )
}

/** Start an orchestrated project-scoped workflow run */
export async function runProjectWorkflow(
  projectId: string,
  params: ProjectWorkflowRunRequest
): Promise<RunWorkflowResponse> {
  return apiPost<RunWorkflowResponse>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/workflow/run`,
    params
  )
}

/** Stop a running project-scoped workflow */
export async function stopProjectWorkflow(
  projectId: string,
  params: { workflow?: string; instance_id?: string }
): Promise<{ status: string }> {
  return apiPost<{ status: string }>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/workflow/stop`,
    params
  )
}

/** Get agent sessions for one project-scoped instance */
export async function getProjectAgentSessions(
  projectId: string,
  instanceId: string
): Promise<ProjectAgentSessionsResponse> {
  return apiGet<ProjectAgentSessionsResponse>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/agents?instance_id=${encodeURIComponent(instanceId)}`
  )
}

/** Get findings for one workflow instance */
export async function getWorkflowInstanceFindings(
  instanceId: string
): Promise<WorkflowInstanceFindingsResponse> {
  return apiGet<WorkflowInstanceFindingsResponse>(
    `/api/v1/workflow-instances/${encodeURIComponent(instanceId)}/findings`
  )
}

/** Restart an agent in a project-scoped workflow */
export async function restartProjectAgent(
  projectId: string,
  params: RestartAgentRequest
): Promise<{ status: string }> {
  return apiPost<{ status: string }>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/workflow/restart`,
    params
  )
}

/** Retry a failed workflow from the failed layer (project-scoped) */
export async function retryFailedProjectAgent(
  projectId: string,
  params: RestartAgentRequest
): Promise<{ status: string }> {
  return apiPost<{ status: string }>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/workflow/retry-failed`,
    params
  )
}

/** Take interactive control of a running agent (project-scoped) */
export async function takeControlProject(
  projectId: string,
  params: TakeControlRequest
): Promise<TakeControlResponse> {
  return apiPost<TakeControlResponse>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/workflow/take-control`,
    params
  )
}

/** Resume a finished agent session (project-scoped) */
export async function resumeSessionProject(
  projectId: string,
  params: ResumeSessionRequest
): Promise<TakeControlResponse> {
  return apiPost<TakeControlResponse>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/workflow/resume-session`,
    params
  )
}

/** Delete a completed/failed project workflow instance */
export async function deleteProjectWorkflowInstance(
  projectId: string,
  instanceId: string
): Promise<{ message: string }> {
  return apiDelete<{ message: string }>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/workflow/${encodeURIComponent(instanceId)}`
  )
}

/** Get project findings */
export async function getProjectFindings(
  projectId: string
): Promise<Record<string, unknown>> {
  return apiGet<Record<string, unknown>>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/findings`
  )
}

/** Upsert a project finding (create or update) */
export async function upsertProjectFinding(
  projectId: string,
  key: string,
  value: unknown
): Promise<Record<string, unknown>> {
  return apiPost<Record<string, unknown>>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/findings`,
    { key, value }
  )
}

/** Delete a project finding by key */
export async function deleteProjectFinding(
  projectId: string,
  key: string
): Promise<{ message: string }> {
  return apiDelete<{ message: string }>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/findings/${encodeURIComponent(key)}`
  )
}

/** Toggle graceful stop-after-iteration for a running endless-loop project workflow */
export async function setStopEndlessLoopAfterIteration(
  projectId: string,
  instanceId: string,
  stop: boolean
): Promise<{ status: string }> {
  return apiPost<{ status: string }>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/workflow/stop-endless-loop`,
    { instance_id: instanceId, stop }
  )
}

/** Exit interactive session (project-scoped) */
export async function exitInteractiveProject(
  projectId: string,
  params: ExitInteractiveRequest
): Promise<{ status: string }> {
  return apiPost<{ status: string }>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/workflow/exit-interactive`,
    params
  )
}

/** Kill an interactive session (project-scoped, force-terminate without resuming workflow) */
export async function killInteractiveProject(
  projectId: string,
  params: ExitInteractiveRequest
): Promise<{ status: string }> {
  return apiPost<{ status: string }>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/workflow/kill-interactive`,
    params
  )
}

/** Resume a paused (waiting) project-scoped workflow instance */
export async function continueProjectWorkflow(
  projectId: string,
  params: ContinueWorkflowRequest
): Promise<{ status: string }> {
  return apiPost<{ status: string }>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/workflow/continue`,
    params
  )
}

/** Fail an active or waiting project-scoped workflow instance */
export async function failProjectWorkflow(
  projectId: string,
  params: FailWorkflowRequest
): Promise<{ status: string }> {
  return apiPost<{ status: string }>(
    `/api/v1/projects/${encodeURIComponent(projectId)}/workflow/fail`,
    params
  )
}
