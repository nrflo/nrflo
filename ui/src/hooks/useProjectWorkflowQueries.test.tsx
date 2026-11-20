import { describe, it, expect, vi, beforeEach } from 'vitest'
import { renderHook, waitFor, act } from '@testing-library/react'
import {
  useProjectWorkflowWindow,
  useProjectInstanceDetail,
  mergeWorkflowPages,
  withFindings,
} from './useProjectWorkflowQueries'
import { projectWorkflowKeys } from './useTickets'
import * as api from '@/api/projectWorkflows'
import { createTestQueryClient, createWrapper } from '@/test/utils'
import type { WorkflowState } from '@/types/workflow'
import type { ProjectWorkflowResponse } from '@/types/projectWorkflow'

vi.mock('@/stores/projectStore', () => ({
  useProjectStore: (selector: (s: { projectsLoaded: boolean }) => unknown) =>
    selector({ projectsLoaded: true }),
}))

vi.mock('@/api/projectWorkflows', () => ({
  getProjectWorkflow: vi.fn(),
  getProjectAgentSessions: vi.fn(),
  getWorkflowInstanceFindings: vi.fn(),
}))

const wf = (id: string, status = 'completed'): WorkflowState =>
  ({ workflow: 'feature', instance_id: id, status, findings: {} }) as unknown as WorkflowState

const page = (
  ids: string[],
  more: boolean,
  nextBefore: string | null = null
): ProjectWorkflowResponse => ({
  project_id: 'p',
  has_workflow: ids.length > 0,
  state: wf(ids[0] ?? 'none'),
  all_workflows: Object.fromEntries(ids.map((id) => [id, wf(id)])),
  has_more_history: more,
  next_before: nextBefore,
})

describe('useProjectWorkflowWindow', () => {
  beforeEach(() => vi.clearAllMocks())

  it('pages via next_before, merges first-page-wins, and clears hasMoreHistory', async () => {
    const newer = { ...wf('a'), status: 'failed' }
    vi.mocked(api.getProjectWorkflow)
      .mockResolvedValueOnce({ ...page(['a', 'b'], true, 'cur-1'), all_workflows: { a: newer, b: wf('b') } })
      .mockResolvedValueOnce(page(['a', 'c'], false, null))

    const { result } = renderHook(() => useProjectWorkflowWindow('p'), {
      wrapper: createWrapper(createTestQueryClient()),
    })
    await waitFor(() => expect(result.current.hasWorkflow).toBe(true))

    expect(api.getProjectWorkflow).toHaveBeenCalledTimes(1)
    expect(api.getProjectWorkflow).toHaveBeenLastCalledWith('p', undefined)
    expect(result.current.hasMoreHistory).toBe(true)

    await act(async () => {
      await result.current.loadOlder()
    })

    expect(api.getProjectWorkflow).toHaveBeenLastCalledWith('p', { before: 'cur-1' })
    await waitFor(() => expect(result.current.hasMoreHistory).toBe(false))
    expect(Object.keys(result.current.allWorkflows).sort()).toEqual(['a', 'b', 'c'])
    expect(result.current.allWorkflows.a.status).toBe('failed')
  })

  it('does not fetch without a project id and uses the workflow key', async () => {
    const qc = createTestQueryClient()
    const { result } = renderHook(() => useProjectWorkflowWindow(''), { wrapper: createWrapper(qc) })
    expect(result.current.hasWorkflow).toBe(false)
    expect(result.current.allWorkflows).toEqual({})
    expect(api.getProjectWorkflow).not.toHaveBeenCalled()

    vi.mocked(api.getProjectWorkflow).mockResolvedValue(page(['a'], false))
    renderHook(() => useProjectWorkflowWindow('p'), { wrapper: createWrapper(qc) })
    await waitFor(() => expect(qc.getQueryData(projectWorkflowKeys.workflow('p'))).toBeDefined())
  })
})

describe('useProjectInstanceDetail', () => {
  beforeEach(() => vi.clearAllMocks())

  it('does not fetch without an instance id', () => {
    const { result } = renderHook(() => useProjectInstanceDetail('p', null), {
      wrapper: createWrapper(createTestQueryClient()),
    })
    expect(result.current.sessions).toBeUndefined()
    expect(api.getProjectAgentSessions).not.toHaveBeenCalled()
    expect(api.getWorkflowInstanceFindings).not.toHaveBeenCalled()
  })

  it('fetches sessions and findings for the instance and refetches findings on workflow-key invalidation', async () => {
    vi.mocked(api.getProjectAgentSessions).mockResolvedValue({ project_id: 'p', sessions: [{ id: 's1' }] as never })
    vi.mocked(api.getWorkflowInstanceFindings).mockResolvedValue({
      workflow_instance_id: 'wi-1',
      findings: { impl: { k: 'v' } } as never,
      workflow_findings: { wk: 1 },
    })
    const qc = createTestQueryClient()
    const { result } = renderHook(() => useProjectInstanceDetail('p', 'wi-1'), { wrapper: createWrapper(qc) })

    await waitFor(() => expect(result.current.findings).toBeDefined())
    expect(api.getProjectAgentSessions).toHaveBeenCalledWith('p', 'wi-1')
    expect(api.getWorkflowInstanceFindings).toHaveBeenCalledWith('wi-1')
    expect(result.current.sessions).toHaveLength(1)
    expect(result.current.workflowFindings).toEqual({ wk: 1 })

    await act(async () => {
      await qc.invalidateQueries({ queryKey: projectWorkflowKeys.workflow('p') })
    })
    await waitFor(() => expect(api.getWorkflowInstanceFindings).toHaveBeenCalledTimes(2))
  })
})

describe('pure helpers', () => {
  it('mergeWorkflowPages keeps the first entry for duplicate ids', () => {
    const merged = mergeWorkflowPages([
      { ...page(['a'], true), all_workflows: { a: wf('a', 'failed') } },
      { ...page(['a', 'b'], false) },
    ])
    expect(merged.a.status).toBe('failed')
    expect(Object.keys(merged)).toEqual(['a', 'b'])
  })

  it('withFindings overlays fetched findings and falls back to list state', () => {
    expect(withFindings(null, {}, {})).toBeNull()
    const base = { ...wf('a'), findings: { old: {} }, workflow_findings: { o: 1 } } as unknown as WorkflowState
    expect(withFindings(base, undefined, undefined)).toEqual(base)
    const out = withFindings(base, { new: {} } as never, { n: 2 })
    expect(out?.findings).toEqual({ new: {} })
    expect(out?.workflow_findings).toEqual({ n: 2 })
  })
})
