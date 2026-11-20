import { useMemo } from 'react'
import { useInfiniteQuery, useQuery } from '@tanstack/react-query'
import {
  getProjectWorkflow,
  getProjectAgentSessions,
  getWorkflowInstanceFindings,
} from '@/api/projectWorkflows'
import { projectWorkflowKeys, ticketKeys } from '@/hooks/useTickets'
import { useProjectStore } from '@/stores/projectStore'
import type { AgentSession, WorkflowFindings, WorkflowState } from '@/types/workflow'
import type { ProjectWorkflowResponse } from '@/types/projectWorkflow'

export const EMPTY_SESSIONS: AgentSession[] = []

/** Overlay lazily fetched findings onto a list-entry state (list entries carry none). */
export function withFindings(
  state: WorkflowState | null | undefined,
  findings: WorkflowFindings | undefined,
  workflowFindings: Record<string, unknown> | undefined
): WorkflowState | null {
  if (!state) return null
  return { ...state, findings: findings ?? state.findings, workflow_findings: workflowFindings ?? state.workflow_findings }
}

/** Fold all_workflows across pages; the first (freshest) page wins on key collisions. */
export function mergeWorkflowPages(
  pages: ProjectWorkflowResponse[]
): Record<string, WorkflowState> {
  const merged: Record<string, WorkflowState> = {}
  for (const page of pages) {
    for (const [id, state] of Object.entries(page.all_workflows ?? {})) {
      if (!(id in merged)) merged[id] = state
    }
  }
  return merged
}

export function useProjectWorkflowWindow(projectId: string) {
  const projectsLoaded = useProjectStore((s) => s.projectsLoaded)
  const query = useInfiniteQuery({
    queryKey: projectWorkflowKeys.workflow(projectId),
    initialPageParam: '',
    queryFn: ({ pageParam }) =>
      getProjectWorkflow(projectId, pageParam ? { before: pageParam } : undefined),
    getNextPageParam: (last) => (last.has_more_history ? last.next_before ?? undefined : undefined),
    enabled: projectsLoaded && !!projectId,
  })
  const pages = query.data?.pages
  const allWorkflows = useMemo(() => mergeWorkflowPages(pages ?? []), [pages])
  return {
    allWorkflows,
    hasWorkflow: pages?.[0]?.has_workflow ?? false,
    hasMoreHistory: !!query.hasNextPage,
    loadOlder: query.fetchNextPage,
    loadingOlder: query.isFetchingNextPage,
  }
}

export function useProjectInstanceDetail(projectId: string, instanceId: string | null) {
  const projectsLoaded = useProjectStore((s) => s.projectsLoaded)
  const enabled = projectsLoaded && !!projectId && !!instanceId
  const sessionsQuery = useQuery({
    queryKey: [...projectWorkflowKeys.agentSessions(projectId), instanceId],
    queryFn: () => getProjectAgentSessions(projectId, instanceId as string),
    enabled,
  })
  const findingsQuery = useQuery({
    queryKey: projectWorkflowKeys.instanceFindings(projectId, instanceId),
    queryFn: () => getWorkflowInstanceFindings(instanceId as string),
    enabled,
  })
  return {
    sessions: sessionsQuery.data?.sessions,
    findings: findingsQuery.data?.findings,
    workflowFindings: findingsQuery.data?.workflow_findings,
  }
}

export function useTicketInstanceFindings(
  ticketId: string | undefined,
  state: WorkflowState | null | undefined,
  instanceId: string | null
): WorkflowState | null {
  const projectsLoaded = useProjectStore((s) => s.projectsLoaded)
  const query = useQuery({
    queryKey: ticketKeys.instanceFindings(ticketId ?? '', instanceId),
    queryFn: () => getWorkflowInstanceFindings(instanceId as string),
    enabled: projectsLoaded && !!ticketId && !!instanceId,
  })
  return withFindings(state, query.data?.findings, query.data?.workflow_findings)
}
