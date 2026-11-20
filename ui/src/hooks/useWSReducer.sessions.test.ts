import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { QueryClient } from '@tanstack/react-query'
import { dispatchV2Event } from './useWSReducer'
import { sessionKeys } from './useSessions'
import type { WSEventV2 } from './useWSProtocol'

describe('useWSReducer — sessionKeys.all invalidation', () => {
  let queryClient: QueryClient

  beforeEach(() => {
    queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    sessionStorage.clear()
  })

  afterEach(() => {
    sessionStorage.clear()
  })

  function makeEvent(type: string): WSEventV2 {
    return {
      type,
      project_id: 'proj1',
      ticket_id: 'T-1',
      timestamp: '2026-01-01T00:00:00Z',
    }
  }

  it.each([
    'orchestration.started',
    'orchestration.completed',
    'orchestration.failed',
    'orchestration.retried',
    'orchestration.callback',
    'agent.completed',
    'agent.started',
  ])('%s invalidates sessionKeys.all exactly once', (type) => {
    const spy = vi.spyOn(queryClient, 'invalidateQueries')
    dispatchV2Event(makeEvent(type), queryClient)
    const calls = spy.mock.calls.filter(([arg]) => JSON.stringify(arg?.queryKey) === JSON.stringify(sessionKeys.all))
    expect(calls).toHaveLength(1)
  })

  it.each([
    'messages.updated',
    'workflow.updated',
    'plan.drafted',
    'agent.rate_limited',
    'agent.context_updated',
    'findings.updated',
  ])(
    '%s does not invalidate sessionKeys.all',
    (type) => {
      const spy = vi.spyOn(queryClient, 'invalidateQueries')
      dispatchV2Event(makeEvent(type), queryClient)
      const calls = spy.mock.calls.filter(
        ([arg]) => JSON.stringify(arg?.queryKey) === JSON.stringify(sessionKeys.all)
      )
      expect(calls).toHaveLength(0)
    }
  )
})
