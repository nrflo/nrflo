import type { InfiniteData, QueryClient, QueryKey } from '@tanstack/react-query'
import { ticketKeys, projectWorkflowKeys } from './useTickets'
import { throttledInvalidate as inv } from './useWSInvalidate'
import type { WSEventHandler } from './useWSReducerDefs'
import type { WSEventType } from './useWebSocket'
import type {
  AgentSession,
  AgentSessionsResponse,
  WorkflowResponse,
  WorkflowState,
} from '@/types/workflow'
import type { ProjectAgentSessionsResponse, ProjectWorkflowResponse } from '@/types/projectWorkflow'

type Sessions = { sessions: AgentSession[] }
type StateHolder = { state: WorkflowState; all_workflows?: Record<string, WorkflowState> }

function patchState(s: WorkflowState | undefined, sid: string, left: number): WorkflowState | undefined {
  const agents = s?.active_agents
  if (!s || !agents) return s
  let hit = false
  const next = Object.fromEntries(
    Object.entries(agents).map(([k, a]) => {
      if (a.session_id !== sid) return [k, a]
      hit = true
      return [k, { ...a, context_left: left }]
    })
  )
  return hit ? { ...s, active_agents: next } : s
}

function patchHolder<T extends StateHolder>(r: T, sid: string, left: number): T {
  const state = patchState(r.state, sid, left)
  let all = r.all_workflows
  if (all) {
    let changed = false
    const next: Record<string, WorkflowState> = {}
    for (const [id, s] of Object.entries(all)) {
      const p = patchState(s, sid, left) as WorkflowState
      if (p !== s) changed = true
      next[id] = p
    }
    if (changed) all = next
  }
  return state === r.state && all === r.all_workflows ? r : { ...r, state: state as WorkflowState, all_workflows: all }
}

function patchSessions<T extends Sessions>(r: T, sid: string, left: number): T {
  if (!r.sessions.some((s) => s.id === sid)) return r
  return { ...r, sessions: r.sessions.map((s) => (s.id === sid ? { ...s, context_left: left } : s)) }
}

function patchEach<T>(qc: QueryClient, filter: QueryKey, patch: (d: T) => T): boolean {
  let matched = false
  for (const [key, data] of qc.getQueriesData<T>({ queryKey: filter })) {
    if (!data) continue
    const next = patch(data)
    if (next === data) continue
    qc.setQueryData<T>(key, next)
    matched = true
  }
  return matched
}

const isWorkflowResponse = (d: unknown): d is WorkflowResponse =>
  !!d && typeof d === 'object' && 'has_workflow' in d

function patchContext(qc: QueryClient, pid: string, tid: string | undefined, sid: string, left: number): boolean {
  if (tid) {
    const a = patchEach<unknown>(qc, ticketKeys.workflow(tid), (d) =>
      isWorkflowResponse(d) ? patchHolder(d, sid, left) : d
    )
    const b = patchEach<AgentSessionsResponse>(qc, ticketKeys.agentSessions(tid), (d) => patchSessions(d, sid, left))
    return a || b
  }
  const wfKey = projectWorkflowKeys.workflow(pid)
  const wf = qc.getQueryData<InfiniteData<ProjectWorkflowResponse>>(wfKey)
  let a = false
  if (wf?.pages) {
    const pages = wf.pages.map((p) => patchHolder(p, sid, left))
    a = pages.some((p, i) => p !== wf.pages[i])
    if (a) qc.setQueryData<InfiniteData<ProjectWorkflowResponse>>(wfKey, { ...wf, pages })
  }
  const b = patchEach<ProjectAgentSessionsResponse>(qc, projectWorkflowKeys.agentSessions(pid), (d) =>
    patchSessions(d, sid, left)
  )
  return a || b
}

function holders(qc: QueryClient, pid: string, tid: string | undefined): StateHolder[] {
  if (tid) {
    return qc
      .getQueriesData<unknown>({ queryKey: ticketKeys.workflow(tid) })
      .map(([, d]) => d)
      .filter(isWorkflowResponse)
  }
  return qc.getQueryData<InfiniteData<ProjectWorkflowResponse>>(projectWorkflowKeys.workflow(pid))?.pages ?? []
}

function resolveInstance(qc: QueryClient, pid: string, tid: string | undefined, sid: string): string | undefined {
  const filter = tid ? ticketKeys.agentSessions(tid) : projectWorkflowKeys.agentSessions(pid)
  for (const [key, data] of qc.getQueriesData<Sessions>({ queryKey: filter })) {
    const s = data?.sessions?.find((x) => x.id === sid)
    if (s?.workflow_instance_id) return s.workflow_instance_id
    const last = key[key.length - 1]
    if (!tid && typeof last === 'string' && s) return last
  }
  const has = (st?: WorkflowState) => Object.values(st?.active_agents ?? {}).some((a) => a.session_id === sid)
  for (const h of holders(qc, pid, tid)) {
    for (const [id, st] of Object.entries(h.all_workflows ?? {})) if (has(st)) return st.instance_id ?? id
    if (has(h.state)) return h.state.instance_id
  }
  return undefined
}

export const telemetryHandlers: Partial<Record<WSEventType, WSEventHandler>> = {
  'agent.context_updated': (event, qc, isProjectScope) => {
    const sid = (event.data?.session_id as string | undefined) ?? event.session_id
    const left = event.data?.context_left as number | undefined
    const tid = isProjectScope ? undefined : event.ticket_id
    if (sid && left !== undefined && patchContext(qc, event.project_id, tid, sid, left)) return
    inv(qc, tid ? ticketKeys.agentSessions(tid) : projectWorkflowKeys.agentSessions(event.project_id))
  },

  'findings.updated': (event, qc, isProjectScope) => {
    const sid = event.session_id ?? (event.data?.session_id as string | undefined)
    const tid = isProjectScope ? undefined : event.ticket_id
    const iid = sid ? resolveInstance(qc, event.project_id, tid, sid) : undefined
    const keys = tid ? ticketKeys : projectWorkflowKeys
    const scope = tid ?? event.project_id
    inv(qc, iid ? keys.instanceFindings(scope, iid) : keys.instanceFindingsAll(scope))
  },
}
