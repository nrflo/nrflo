import { describe, it, expect, beforeEach, vi } from 'vitest'
import { QueryClient } from '@tanstack/react-query'
import { dispatchV2Event } from './useWSReducer'
import { ticketKeys } from './useTickets'
import type { WSEventV2 } from './useWSProtocol'

describe('useWSReducer - ticket.updated', () => {
  let queryClient: QueryClient

  beforeEach(() => {
    queryClient = new QueryClient({
      defaultOptions: { queries: { retry: false } },
    })
    sessionStorage.clear()
    vi.spyOn(queryClient, 'invalidateQueries')
  })

  const makeEvent = (overrides: Partial<WSEventV2> = {}): WSEventV2 => ({
    type: 'ticket.updated',
    project_id: 'proj1',
    ticket_id: 'tick-updated-1',
    timestamp: '2026-02-15T00:00:00Z',
    ...overrides,
  })

  it('invalidates ticketKeys.status()', () => {
    dispatchV2Event(makeEvent(), queryClient)

    const calls = (queryClient.invalidateQueries as any).mock.calls
    expect(calls.some((call: any) =>
      JSON.stringify(call[0].queryKey).includes('status')
    )).toBe(true)
  })

  it('invalidates ticketKeys.lists()', () => {
    dispatchV2Event(makeEvent(), queryClient)

    const calls = (queryClient.invalidateQueries as any).mock.calls
    expect(calls.some((call: any) =>
      JSON.stringify(call[0].queryKey).includes('list')
    )).toBe(true)
  })

  it('invalidates ticketKeys.detail(ticket_id)', () => {
    dispatchV2Event(makeEvent(), queryClient)

    const calls = (queryClient.invalidateQueries as any).mock.calls
    expect(calls.some((call: any) =>
      JSON.stringify(call[0].queryKey).includes('tick-updated-1')
    )).toBe(true)
  })

  it('invalidates dailyStatsKeys.all', () => {
    dispatchV2Event(makeEvent(), queryClient)

    const calls = (queryClient.invalidateQueries as any).mock.calls
    expect(calls.some((call: any) =>
      JSON.stringify(call[0].queryKey).includes('daily-stats')
    )).toBe(true)
  })

  it('all four keys invalidated in a single dispatch', () => {
    dispatchV2Event(makeEvent(), queryClient)

    const calls = (queryClient.invalidateQueries as any).mock.calls
    const keys = calls.map((call: any) => JSON.stringify(call[0].queryKey))

    expect(keys.some((k: string) => k.includes('status'))).toBe(true)
    expect(keys.some((k: string) => k.includes('list'))).toBe(true)
    expect(keys.some((k: string) => k.includes('detail'))).toBe(true)
    expect(keys.some((k: string) => k.includes('daily-stats'))).toBe(true)
  })


  it('leaves seeded workflow and agents queries un-invalidated', () => {
    const wf = [...ticketKeys.workflow('tick-updated-1'), 'proj1']
    const ag = [...ticketKeys.agentSessions('tick-updated-1'), undefined, 'proj1']
    queryClient.setQueryData(wf, { has_workflow: false })
    queryClient.setQueryData(ag, { sessions: [] })
    dispatchV2Event(makeEvent(), queryClient)
    expect(queryClient.getQueryState(wf)?.isInvalidated).toBe(false)
    expect(queryClient.getQueryState(ag)?.isInvalidated).toBe(false)
  })
})
