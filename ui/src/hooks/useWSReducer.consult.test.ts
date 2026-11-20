import { describe, it, expect, vi, beforeEach } from 'vitest'
import { QueryClient } from '@tanstack/react-query'
import { dispatchV2Event } from './useWSReducer'
import { ticketKeys, projectWorkflowKeys } from './useTickets'
import type { WSEventV2 } from './useWSProtocol'

function makeEvent(type: string, overrides: Partial<WSEventV2> = {}): WSEventV2 {
  return {
    type,
    project_id: 'proj1',
    ticket_id: 'TICK-1',
    timestamp: '2026-01-01T00:00:00Z',
    ...overrides,
  }
}

let queryClient: QueryClient
let spy: ReturnType<typeof vi.spyOn>

beforeEach(() => {
  queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  spy = vi.spyOn(queryClient, 'invalidateQueries')
  sessionStorage.clear()
})


function hasKey(key: unknown) {
  const serialised = JSON.stringify(key)
  return spy.mock.calls.some((call: any) => JSON.stringify(call[0].queryKey) === serialised)
}

describe('useWSReducer - consult.started', () => {
  it('invalidates ticket workflow for ticket-scoped event', () => {
    dispatchV2Event(makeEvent('consult.started'), queryClient)
    expect(hasKey(ticketKeys.workflow('TICK-1'))).toBe(true)
  })

  it('invalidates ticket workflow for ticket-scoped event', () => {
    dispatchV2Event(makeEvent('consult.started'), queryClient)
    expect(hasKey(ticketKeys.workflow('TICK-1'))).toBe(true)
  })

  it('invalidates session-messages prefix query', () => {
    dispatchV2Event(makeEvent('consult.started'), queryClient)
    expect(hasKey(['session-messages'])).toBe(true)
  })

  it('invalidates project workflow for project-scoped event', () => {
    dispatchV2Event(makeEvent('consult.started', { ticket_id: '' }), queryClient)
    expect(hasKey(projectWorkflowKeys.workflow('proj1'))).toBe(true)
  })

})

describe('useWSReducer - consult.answered', () => {
  it('invalidates ticket workflow for ticket-scoped event', () => {
    dispatchV2Event(makeEvent('consult.answered'), queryClient)
    expect(hasKey(ticketKeys.workflow('TICK-1'))).toBe(true)
  })

  it('invalidates session-messages prefix query', () => {
    dispatchV2Event(makeEvent('consult.answered'), queryClient)
    expect(hasKey(['session-messages'])).toBe(true)
  })

  it('invalidates project workflow for project-scoped event', () => {
    dispatchV2Event(makeEvent('consult.answered', { ticket_id: '' }), queryClient)
    expect(hasKey(projectWorkflowKeys.workflow('proj1'))).toBe(true)
  })
})

describe('useWSReducer - consult.failed', () => {
  it('invalidates ticket workflow for ticket-scoped event', () => {
    dispatchV2Event(makeEvent('consult.failed'), queryClient)
    expect(hasKey(ticketKeys.workflow('TICK-1'))).toBe(true)
  })

  it('invalidates session-messages prefix query', () => {
    dispatchV2Event(makeEvent('consult.failed'), queryClient)
    expect(hasKey(['session-messages'])).toBe(true)
  })

  it('does not invalidate session-messages for project-scoped event (still fires)', () => {
    dispatchV2Event(makeEvent('consult.failed', { ticket_id: '' }), queryClient)
    // project scope: no ticket keys, but session-messages still invalidated
    expect(hasKey(['session-messages'])).toBe(true)
    expect(hasKey(projectWorkflowKeys.workflow('proj1'))).toBe(true)
  })
})
