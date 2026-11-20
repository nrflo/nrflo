import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { getShims, windowReturn, detailReturn } from '@/test/projectWorkflowMocks'
import { ProjectWorkflowsPage } from './ProjectWorkflowsPage'
import type { WorkflowState } from '@/types/workflow'

vi.mock('@/stores/projectStore', () => ({
  useProjectStore: (selector: (s: { currentProject: string; projects: unknown[]; projectsLoaded: boolean }) => unknown) =>
    selector({
      currentProject: 'test-project',
      projects: [{ id: 'test-project', name: 'Test Project', root_path: '/test', default_branch: null, created_at: '', updated_at: '' }],
      projectsLoaded: true,
    }),
}))

vi.mock('@/hooks/useProjectWorkflowQueries', async () => {
  const actual = await vi.importActual<typeof import('@/hooks/useProjectWorkflowQueries')>('@/hooks/useProjectWorkflowQueries')
  return {
    ...actual,
    useProjectWorkflowWindow: vi.fn(),
    useProjectInstanceDetail: vi.fn(),
  }
})

vi.mock('@/hooks/useTickets', async () => {
  const actual = await vi.importActual<typeof import('@/hooks/useTickets')>('@/hooks/useTickets')
  return {
    ...actual,
    useRunProjectWorkflow: vi.fn(),
    useStopProjectWorkflow: vi.fn(),
    useRetryFailedProjectAgent: vi.fn(),
    useDeleteProjectWorkflowInstance: vi.fn(),
  }
})

vi.mock('@/api/workflows', () => ({
  listWorkflowDefs: vi.fn().mockResolvedValue({
    feature: { description: 'Feature', scope_type: 'project', phases: [{ id: 'setup', agent: 'setup', layer: 0 }] },
  }),
}))

vi.mock('@/api/agentDefs', () => ({
  listAgentDefs: vi.fn().mockResolvedValue([
    { id: 'setup', model: 'sonnet', timeout: 300, prompt: 'test', workflow_id: 'feature', project_id: 'test-project', created_at: '', updated_at: '' },
  ]),
}))

vi.mock('./WorkflowTabContent', () => ({
  WorkflowTabContent: ({ displayedState }: any) => (
    <div data-testid="workflow-tab-content" data-findings={JSON.stringify(displayedState?.findings ?? null)} />
  ),
}))


// IDs exactly 8 chars so shortId === full ID (e.g. '#compins1')
const makeCompleted = (id: string, workflow: string, agentCount: number, completedAt: string | undefined = '2026-01-01T05:00:00Z'): WorkflowState => ({
  workflow,
  instance_id: id,
  version: 4,
  scope_type: 'project',
  current_phase: 'verification',
  status: 'completed',
  completed_at: completedAt,
  total_duration_sec: 3600,
  phases: { verification: { status: 'completed', result: 'pass' } },
  phase_order: ['verification'],
  active_agents: {},
  agent_history: Array.from({ length: agentCount }, (_, i) => ({
    agent_id: `${id}-a${i}`,
    agent_type: 'setup-analyzer',
    phase: 'verification',
    session_id: `${id}-s${i}`,
    model_id: 'claude-sonnet-4-5',
    result: 'pass' as const,
    started_at: '2026-01-01T00:00:00Z',
    ended_at: '2026-01-01T01:00:00Z',
  })),
  findings: {},
})

function renderPage() {
  const queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return render(
    <QueryClientProvider client={queryClient}>
      <ProjectWorkflowsPage />
    </QueryClientProvider>
  )
}

describe('ProjectWorkflowsPage — bounded history', () => {
  let windowHook: any
  let detailHook: any

  beforeEach(async () => {
    const hooks = await import('@/hooks/useTickets')
    const q = await import('@/hooks/useProjectWorkflowQueries')
    windowHook = q.useProjectWorkflowWindow as any
    detailHook = q.useProjectInstanceDetail as any
    vi.clearAllMocks()
    ;(await getShims()).useProjectAgentSessions.mockReturnValue({ data: { project_id: 'test-project', sessions: [] } })
    ;(hooks.useRunProjectWorkflow as any).mockReturnValue({ mutateAsync: vi.fn(), isPending: false, isError: false, error: null })
    ;(hooks.useStopProjectWorkflow as any).mockReturnValue({ mutate: vi.fn(), isPending: false })
    ;(hooks.useRetryFailedProjectAgent as any).mockReturnValue({ mutate: vi.fn(), isPending: false, variables: null })
    ;(hooks.useDeleteProjectWorkflowInstance as any).mockReturnValue({ mutate: vi.fn(), isPending: false })
  })

  const setWindow = (hasMoreHistory: boolean, loadOlder = vi.fn(), loadingOlder = false) => {
    const inst = makeCompleted('compins1', 'feature', 1)
    windowHook.mockReturnValue(
      windowReturn({ has_workflow: true, all_workflows: { compins1: inst } }, { hasMoreHistory, loadOlder, loadingOlder })
    )
  }

  it('shows Load older on Completed when more history exists and calls loadOlder on click', async () => {
    const user = userEvent.setup()
    const loadOlder = vi.fn()
    setWindow(true, loadOlder)
    renderPage()

    expect(screen.getByRole('button', { name: /Completed \(1\+\)/ })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /Completed/ }))
    await user.click(screen.getByRole('button', { name: 'Load older' }))
    expect(loadOlder).toHaveBeenCalledTimes(1)
  })

  it('disables Load older while fetching the next page', async () => {
    const user = userEvent.setup()
    setWindow(true, vi.fn(), true)
    renderPage()
    await user.click(screen.getByRole('button', { name: /Completed/ }))
    expect(screen.getByRole('button', { name: 'Load older' })).toBeDisabled()
  })

  it('hides Load older and the + badge when history is exhausted', async () => {
    const user = userEvent.setup()
    setWindow(false)
    renderPage()

    expect(screen.getByRole('button', { name: 'Completed (1)' })).toBeInTheDocument()
    await user.click(screen.getByRole('button', { name: /Completed/ }))
    expect(screen.queryByRole('button', { name: 'Load older' })).not.toBeInTheDocument()
  })

  it('merges lazily fetched findings into the displayed state and requests the selected instance', async () => {
    const user = userEvent.setup()
    setWindow(false)
    detailHook.mockReturnValue(detailReturn({ sessions: [] }, { findings: { impl: { k: 'v' } } }))
    renderPage()
    await user.click(screen.getByRole('button', { name: /Completed/ }))

    await waitFor(() =>
      expect(screen.getByTestId('workflow-tab-content')).toHaveAttribute('data-findings', '{"impl":{"k":"v"}}')
    )
    expect(detailHook).toHaveBeenCalledWith('test-project', 'compins1')
  })
})
