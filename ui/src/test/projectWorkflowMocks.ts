import { vi } from 'vitest'
import type { ProjectWorkflowResponse, ProjectAgentSessionsResponse } from '@/types/projectWorkflow'

type Mockable = { mockReturnValue: (v: unknown) => unknown }

export function windowReturn(
  data: Partial<ProjectWorkflowResponse> | undefined,
  overrides: Record<string, unknown> = {}
) {
  return {
    allWorkflows: data?.all_workflows ?? {},
    hasWorkflow: data?.has_workflow ?? false,
    hasMoreHistory: false,
    loadOlder: vi.fn(),
    loadingOlder: false,
    ...overrides,
  }
}

export function detailReturn(
  data: Partial<ProjectAgentSessionsResponse> | undefined,
  overrides: Record<string, unknown> = {}
) {
  return { sessions: data?.sessions, findings: undefined, workflowFindings: undefined, ...overrides }
}

/** Accepts the legacy `{ data }` shape and feeds the new hook return shapes into the mocks. */
export function legacyShims(windowMock: Mockable, detailMock: Mockable) {
  return {
    useProjectWorkflow: {
      mockReturnValue: (v: { data?: Partial<ProjectWorkflowResponse> }) =>
        windowMock.mockReturnValue(windowReturn(v.data)),
    },
    useProjectAgentSessions: {
      mockReturnValue: (v: { data?: Partial<ProjectAgentSessionsResponse> }) =>
        detailMock.mockReturnValue(detailReturn(v.data)),
    },
  }
}

/** Shims bound to the (vi.mock'ed) project workflow query hooks of the calling test file. */
export async function getShims() {
  const q = await import('@/hooks/useProjectWorkflowQueries')
  return legacyShims(q.useProjectWorkflowWindow as never, q.useProjectInstanceDetail as never)
}
