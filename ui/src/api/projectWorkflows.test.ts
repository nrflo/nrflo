import { describe, it, expect, vi, beforeEach } from 'vitest'
import { getProjectWorkflow, getProjectAgentSessions, getWorkflowInstanceFindings } from './projectWorkflows'
import * as client from './client'

vi.mock('./client')

describe('project workflow read endpoints', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(client.apiGet).mockResolvedValue({})
  })

  it('getProjectWorkflow omits the query string without options and encodes before/limit', async () => {
    await getProjectWorkflow('my proj')
    expect(client.apiGet).toHaveBeenLastCalledWith('/api/v1/projects/my%20proj/workflow')
    await getProjectWorkflow('p', { before: '2026-01-01T00:00:00Z|id/1', limit: 25 })
    expect(client.apiGet).toHaveBeenLastCalledWith(
      `/api/v1/projects/p/workflow?before=${encodeURIComponent('2026-01-01T00:00:00Z|id/1')}&limit=25`
    )
  })

  it('getProjectAgentSessions passes the encoded instance_id', async () => {
    await getProjectAgentSessions('p', 'wi 1&x')
    expect(client.apiGet).toHaveBeenLastCalledWith('/api/v1/projects/p/agents?instance_id=wi%201%26x')
  })

  it('getWorkflowInstanceFindings hits the per-instance findings path', async () => {
    await getWorkflowInstanceFindings('wi/1')
    expect(client.apiGet).toHaveBeenLastCalledWith('/api/v1/workflow-instances/wi%2F1/findings')
  })
})
