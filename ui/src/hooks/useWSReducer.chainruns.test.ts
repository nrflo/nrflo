import { describe, it, expect, beforeEach } from 'vitest'
import { QueryClient } from '@tanstack/react-query'
import { dispatchV2Event } from './useWSReducer'
import { workflowChainRunKeys } from './useWorkflowChains'
import type { WSEventV2 } from './useWSProtocol'

const CHAIN_RUN_EVENTS = [
  'chain.run_started',
  'chain.step_started',
  'chain.step_completed',
  'chain.run_completed',
  'chain.run_failed',
] as const

function makeEvent(type: string): WSEventV2 {
  return {
    type,
    project_id: 'proj1',
    ticket_id: '',
    timestamp: '2026-01-01T00:00:00Z',
  }
}

describe('useWSReducer - chain run events', () => {
  let queryClient: QueryClient
  let spy: ReturnType<typeof vi.spyOn>

  beforeEach(() => {
    queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    spy = vi.spyOn(queryClient, 'invalidateQueries')
    sessionStorage.clear()
  })


  CHAIN_RUN_EVENTS.forEach((eventType, idx) => {
    it(`${eventType} invalidates workflowChainRunKeys.all`, () => {
      dispatchV2Event(makeEvent(eventType, idx + 1), queryClient)

      const expectedKey = JSON.stringify(workflowChainRunKeys.all)
      expect(
        spy.mock.calls.some((call: any) =>
          JSON.stringify(call[0].queryKey) === expectedKey
        )
      ).toBe(true)
    })
  })

  it('a burst of chain run events coalesces into leading + trailing invalidations', () => {
    vi.useFakeTimers()
    CHAIN_RUN_EVENTS.forEach((type, idx) => {
      dispatchV2Event(makeEvent(type, idx + 100), queryClient)
    })

    const expectedKey = JSON.stringify(workflowChainRunKeys.all)
    const countCalls = () => spy.mock.calls.filter((call: any) =>
      JSON.stringify(call[0].queryKey) === expectedKey
    ).length
    expect(countCalls()).toBe(1) // leading edge fires immediately
    vi.advanceTimersByTime(1100)
    expect(countCalls()).toBe(2) // trailing flush covers the burst
    vi.useRealTimers()
  })
})
