import { describe, it, expect, beforeEach, vi } from 'vitest'
import { QueryClient } from '@tanstack/react-query'
import { dispatchV2Event } from './useWSReducer'
import { artifactKeys } from './useArtifacts'
import type { WSEventV2 } from './useWSProtocol'

describe('useWSReducer — artifact events', () => {
  let queryClient: QueryClient

  beforeEach(() => {
    queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    sessionStorage.clear()
  })

  afterEach(() => {
    sessionStorage.clear()
  })

  function makeEvent(type: string, workflowInstanceId?: string): WSEventV2 {
    return {
      type,
      project_id: 'proj1',
      ticket_id: '',
      timestamp: '2026-01-01T00:00:00Z',
      ...(workflowInstanceId ? { data: { workflow_instance_id: workflowInstanceId } } : {}),
    }
  }

  it('artifact.created invalidates artifactKeys.instance for the workflow instance', () => {
    const spy = vi.spyOn(queryClient, 'invalidateQueries')
    dispatchV2Event(makeEvent('artifact.created', 'wfi-abc'), queryClient)

    expect(spy).toHaveBeenCalledWith(
      expect.objectContaining({ queryKey: artifactKeys.instance('wfi-abc') })
    )
  })

  it('artifact.deleted invalidates artifactKeys.instance for the workflow instance', () => {
    const spy = vi.spyOn(queryClient, 'invalidateQueries')
    dispatchV2Event(makeEvent('artifact.deleted', 'wfi-xyz'), queryClient)

    expect(spy).toHaveBeenCalledWith(
      expect.objectContaining({ queryKey: artifactKeys.instance('wfi-xyz') })
    )
  })

  it('artifact.created with no workflow_instance_id does not call invalidateQueries', () => {
    const spy = vi.spyOn(queryClient, 'invalidateQueries')
    dispatchV2Event(makeEvent('artifact.created'), queryClient)

    const artifactCalls = spy.mock.calls.filter(([arg]) =>
      JSON.stringify(arg).includes('artifacts')
    )
    expect(artifactCalls).toHaveLength(0)
  })

  it('artifact.deleted with no workflow_instance_id does not call invalidateQueries', () => {
    const spy = vi.spyOn(queryClient, 'invalidateQueries')
    dispatchV2Event(makeEvent('artifact.deleted'), queryClient)

    const artifactCalls = spy.mock.calls.filter(([arg]) =>
      JSON.stringify(arg).includes('artifacts')
    )
    expect(artifactCalls).toHaveLength(0)
  })

})
