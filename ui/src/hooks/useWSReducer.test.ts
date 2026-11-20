import { describe, it, expect, beforeEach, afterEach, vi } from 'vitest'
import { QueryClient } from '@tanstack/react-query'
import { dispatchV2Event } from './useWSReducer'
import type { WSEventV2 } from './useWSProtocol'

describe('useWSReducer', () => {
  let queryClient: QueryClient

  beforeEach(() => {
    queryClient = new QueryClient({
      defaultOptions: {
        queries: { retry: false },
      },
    })
    sessionStorage.clear()
  })

  afterEach(() => {
    sessionStorage.clear()
  })

  describe('dispatchV2Event - event routing', () => {
    beforeEach(() => {
      // Spy on invalidateQueries
      vi.spyOn(queryClient, 'invalidateQueries')
    })

    it('routes agent.started to correct invalidations (ticket scope)', () => {
      const event: WSEventV2 = {
        type: 'agent.started',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-14T00:00:00Z',
      }

      dispatchV2Event(event, queryClient)

      // Should invalidate ticket detail, workflow, and agent sessions
      expect(queryClient.invalidateQueries).toHaveBeenCalled()
    })

    it('routes agent.started to correct invalidations (project scope)', () => {
      const event: WSEventV2 = {
        type: 'agent.started',
        project_id: 'proj1',
        ticket_id: '', // Empty ticket_id = project scope
        timestamp: '2026-02-14T00:00:00Z',
      }

      dispatchV2Event(event, queryClient)

      // Should invalidate project workflow and agent sessions
      expect(queryClient.invalidateQueries).toHaveBeenCalled()
    })

    it('routes agent.completed event', () => {
      const event: WSEventV2 = {
        type: 'agent.completed',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-14T00:00:00Z',
      }

      dispatchV2Event(event, queryClient)
      expect(queryClient.invalidateQueries).toHaveBeenCalled()
    })

    it('agent.completed (ticket scope) invalidates ticketKeys.lists()', () => {
      const localQC = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQC, 'invalidateQueries')

      const event: WSEventV2 = {
        type: 'agent.completed',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-14T00:00:00Z',
      }

      dispatchV2Event(event, localQC)

      const keys = spy.mock.calls.map((c: any) => JSON.stringify(c[0].queryKey))
      expect(keys.some(k => k.includes('tickets') && k.includes('list'))).toBe(true)
    })

    it('agent.completed (project scope) does NOT invalidate ticketKeys.lists()', () => {
      const localQC = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQC, 'invalidateQueries')

      const event: WSEventV2 = {
        type: 'agent.completed',
        project_id: 'proj1',
        ticket_id: '',
        timestamp: '2026-02-14T00:00:00Z',
      }

      dispatchV2Event(event, localQC)

      const keys = spy.mock.calls.map((c: any) => JSON.stringify(c[0].queryKey))
      expect(keys.some(k => k.includes('tickets') && k.includes('list'))).toBe(false)
    })

    it('routes agent.continued event', () => {
      const event: WSEventV2 = {
        type: 'agent.continued',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-14T00:00:00Z',
      }

      dispatchV2Event(event, queryClient)
      expect(queryClient.invalidateQueries).toHaveBeenCalled()
    })

    it('routes agent.take_control event (ticket scope) — invalidates workflow and agent sessions', () => {
      const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

      const event: WSEventV2 = {
        type: 'agent.take_control',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-14T00:00:00Z',
      }

      dispatchV2Event(event, localQueryClient)

      const calls = spy.mock.calls
      // Invalidates workflow query
      expect(calls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('workflow')
      )).toBe(true)
      // Invalidates agent sessions (key contains 'agents')
      expect(calls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('agents')
      )).toBe(true)
      // Also invalidates ticket detail
      expect(calls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('detail')
      )).toBe(true)
    })

    it('routes agent.take_control event (project scope) — invalidates project workflow and agent sessions', () => {
      const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

      const event: WSEventV2 = {
        type: 'agent.take_control',
        project_id: 'proj1',
        ticket_id: '', // project scope
        timestamp: '2026-02-14T00:00:00Z',
      }

      dispatchV2Event(event, localQueryClient)

      const calls = spy.mock.calls
      // Invalidates project workflow query
      expect(calls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('workflow')
      )).toBe(true)
      // Invalidates agent sessions (key contains 'agents')
      expect(calls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('agents')
      )).toBe(true)
      // Does NOT invalidate ticket detail (project scope)
      expect(calls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('detail')
      )).toBe(false)
    })

    it('agent.take_control does NOT invalidate ticket list', () => {
      const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

      const event: WSEventV2 = {
        type: 'agent.take_control',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-14T00:00:00Z',
      }

      dispatchV2Event(event, localQueryClient)

      const calls = spy.mock.calls
      // Should NOT invalidate tickets list
      expect(calls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('tickets') &&
        JSON.stringify(call[0].queryKey).includes('list')
      )).toBe(false)
    })

    it('routes agent.context_updated to ticketKeys.workflow and detail (ticket scope)', () => {
      const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

      const event: WSEventV2 = {
        type: 'agent.context_updated',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-14T00:00:00Z',
        data: { session_id: 'sess-abc', context_left: 42000 },
      }

      dispatchV2Event(event, localQueryClient)

      const calls = spy.mock.calls
      expect(calls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('workflow')
      )).toBe(true)
      expect(calls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('detail')
      )).toBe(true)
    })

    it('routes agent.context_updated to projectWorkflowKeys.workflow (project scope)', () => {
      const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

      const event: WSEventV2 = {
        type: 'agent.context_updated',
        project_id: 'proj1',
        ticket_id: '', // project scope
        timestamp: '2026-02-14T00:00:00Z',
        data: { session_id: 'sess-abc', context_left: 20000 },
      }

      dispatchV2Event(event, localQueryClient)

      const calls = spy.mock.calls
      expect(calls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('workflow')
      )).toBe(true)
    })

    it('agent.context_updated does not invalidate agentSessions (unlike agent.started)', () => {
      const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

      const event: WSEventV2 = {
        type: 'agent.context_updated',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-14T00:00:00Z',
        data: { session_id: 'sess-abc', context_left: 10000 },
      }

      dispatchV2Event(event, localQueryClient)

      const calls = spy.mock.calls
      expect(calls.every((call: any) =>
        !JSON.stringify(call[0].queryKey).includes('agents')
      )).toBe(true)
    })

    it('routes findings.updated event', () => {
      const event: WSEventV2 = {
        type: 'findings.updated',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-14T00:00:00Z',
      }

      dispatchV2Event(event, queryClient)
      expect(queryClient.invalidateQueries).toHaveBeenCalled()
    })

    it('routes messages.updated event and only invalidates the session-messages query', () => {
      const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

      const event: WSEventV2 = {
        type: 'messages.updated',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-14T00:00:00Z',
        data: { session_id: 'sess-123' },
      }

      dispatchV2Event(event, localQueryClient)

      const calls = spy.mock.calls
      expect(calls.length).toBe(1)
      expect(JSON.stringify(calls[0][0].queryKey)).toContain('session-messages')
    })

    it('does not invalidate the project workflow query on messages.updated', () => {
      const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

      const event: WSEventV2 = {
        type: 'messages.updated',
        project_id: 'proj1',
        ticket_id: '', // project scope
        timestamp: '2026-02-14T00:00:00Z',
        data: { session_id: 'sess-456' },
      }

      dispatchV2Event(event, localQueryClient)

      const calls = spy.mock.calls
      expect(calls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('project-workflows')
      )).toBe(false)
    })

    it('routes chain.updated event', () => {
      const event: WSEventV2 = {
        type: 'chain.updated',
        project_id: 'proj1',
        ticket_id: '',
        timestamp: '2026-02-14T00:00:00Z',
        data: { chain_id: 'chain-456' },
      }

      dispatchV2Event(event, queryClient)
      expect(queryClient.invalidateQueries).toHaveBeenCalled()
    })

    it('routes workflow_def.created event', () => {
      const event: WSEventV2 = {
        type: 'workflow_def.created',
        project_id: 'proj1',
        ticket_id: '',
        timestamp: '2026-02-14T00:00:00Z',
      }

      dispatchV2Event(event, queryClient)
      expect(queryClient.invalidateQueries).toHaveBeenCalled()
    })

    it('routes orchestration events', () => {
      const orchestrationTypes = [
        'orchestration.started',
        'orchestration.completed',
        'orchestration.failed',
        'orchestration.retried',
        'orchestration.callback',
      ] as const

      orchestrationTypes.forEach((type) => {
        const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
        const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

        const event: WSEventV2 = {
          type,
          project_id: 'proj1',
          ticket_id: 'tick1',
          timestamp: '2026-02-14T00:00:00Z',
        }

        dispatchV2Event(event, localQueryClient)
        expect(spy).toHaveBeenCalled()
      })
    })

    it('handles unknown event types gracefully', () => {
      const event: WSEventV2 = {
        type: 'unknown.event' as any,
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-14T00:00:00Z',
      }

      expect(() => dispatchV2Event(event, queryClient)).not.toThrow()
    })

    it('phase.started is not handled — no query invalidations (dead handler removed)', () => {
      const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

      const event = {
        type: 'phase.started',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-20T00:00:00Z',
      }

      expect(() => dispatchV2Event(event as any, localQueryClient)).not.toThrow()
      expect(spy).not.toHaveBeenCalled()
    })

    it('phase.completed is not handled — no query invalidations (dead handler removed)', () => {
      const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

      const event = {
        type: 'phase.completed',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-20T00:00:00Z',
      }

      expect(() => dispatchV2Event(event as any, localQueryClient)).not.toThrow()
      expect(spy).not.toHaveBeenCalled()
    })

    it('agent.started still invalidates workflow queries after phase handlers removed', () => {
      const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

      const event: WSEventV2 = {
        type: 'agent.started',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-20T00:00:00Z',
      }

      dispatchV2Event(event, localQueryClient)

      expect(spy).toHaveBeenCalled()
      expect(spy.mock.calls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('workflow')
      )).toBe(true)
    })

    it('agent.completed still invalidates workflow queries after phase handlers removed', () => {
      const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

      const event: WSEventV2 = {
        type: 'agent.completed',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-20T00:00:00Z',
      }

      dispatchV2Event(event, localQueryClient)

      expect(spy).toHaveBeenCalled()
      expect(spy.mock.calls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('workflow')
      )).toBe(true)
    })
  })

  describe('dispatchV2Event - cache patches', () => {
    it('does not throw when query data is not cached yet', () => {
      const event: WSEventV2 = {
        type: 'workflow.updated',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-14T00:00:00Z',
      }

      // Cache is empty - should not throw
      expect(() => dispatchV2Event(event, queryClient)).not.toThrow()
    })
  })

  describe('orchestration events - ticket status invalidation', () => {
    beforeEach(() => {
      vi.spyOn(queryClient, 'invalidateQueries')
    })

    it('orchestration.started invalidates status, lists, and dailyStats for ticket-scoped events', () => {
      const event: WSEventV2 = {
        type: 'orchestration.started',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-15T00:00:00Z',
      }

      dispatchV2Event(event, queryClient)

      // Verify all expected invalidations happened
      const invalidateCalls = (queryClient.invalidateQueries as any).mock.calls

      // Should invalidate workflow queries
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('workflow')
      )).toBe(true)

      // Should invalidate ticketKeys.status()
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('status')
      )).toBe(true)

      // Should invalidate ticketKeys.lists()
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('list')
      )).toBe(true)

      // Should invalidate dailyStatsKeys.all
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('daily-stats')
      )).toBe(true)
    })

    it('orchestration.completed invalidates status, lists, and dailyStats for ticket-scoped events', () => {
      const event: WSEventV2 = {
        type: 'orchestration.completed',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-15T00:00:00Z',
      }

      dispatchV2Event(event, queryClient)

      const invalidateCalls = (queryClient.invalidateQueries as any).mock.calls

      // Should invalidate workflow queries
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('workflow')
      )).toBe(true)

      // Should invalidate ticketKeys.status()
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('status')
      )).toBe(true)

      // Should invalidate ticketKeys.lists()
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('list')
      )).toBe(true)

      // Should invalidate dailyStatsKeys.all
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('daily-stats')
      )).toBe(true)
    })

    it('orchestration.failed invalidates status, lists, and dailyStats for ticket-scoped events', () => {
      const event: WSEventV2 = {
        type: 'orchestration.failed',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-15T00:00:00Z',
      }

      dispatchV2Event(event, queryClient)

      const invalidateCalls = (queryClient.invalidateQueries as any).mock.calls

      // Should invalidate workflow queries
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('workflow')
      )).toBe(true)

      // Should invalidate ticketKeys.status()
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('status')
      )).toBe(true)

      // Should invalidate ticketKeys.lists()
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('list')
      )).toBe(true)

      // Should invalidate dailyStatsKeys.all
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('daily-stats')
      )).toBe(true)
    })

    it('orchestration.started does NOT invalidate status/lists/dailyStats for project-scoped events', () => {
      const event: WSEventV2 = {
        type: 'orchestration.started',
        project_id: 'proj1',
        ticket_id: '', // Empty ticket_id = project scope
        timestamp: '2026-02-15T00:00:00Z',
      }

      const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

      dispatchV2Event(event, localQueryClient)

      const invalidateCalls = spy.mock.calls

      // Should invalidate project workflow
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('workflow')
      )).toBe(true)

      // Should NOT invalidate ticketKeys.status()
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('tickets') &&
        JSON.stringify(call[0].queryKey).includes('status')
      )).toBe(false)

      // Should NOT invalidate ticketKeys.lists()
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('tickets') &&
        JSON.stringify(call[0].queryKey).includes('list')
      )).toBe(false)

      // Should NOT invalidate dailyStatsKeys.all
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('daily-stats')
      )).toBe(false)
    })

    it('orchestration.completed does NOT invalidate status/lists/dailyStats for project-scoped events', () => {
      const event: WSEventV2 = {
        type: 'orchestration.completed',
        project_id: 'proj1',
        ticket_id: '', // Empty ticket_id = project scope
        timestamp: '2026-02-15T00:00:00Z',
      }

      const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

      dispatchV2Event(event, localQueryClient)

      const invalidateCalls = spy.mock.calls

      // Should invalidate project workflow
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('workflow')
      )).toBe(true)

      // Should NOT invalidate ticket-specific queries
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('tickets') &&
        JSON.stringify(call[0].queryKey).includes('status')
      )).toBe(false)

      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('tickets') &&
        JSON.stringify(call[0].queryKey).includes('list')
      )).toBe(false)

      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('daily-stats')
      )).toBe(false)
    })

    it('orchestration.failed does NOT invalidate status/lists/dailyStats for project-scoped events', () => {
      const event: WSEventV2 = {
        type: 'orchestration.failed',
        project_id: 'proj1',
        ticket_id: '', // Empty ticket_id = project scope
        timestamp: '2026-02-15T00:00:00Z',
      }

      const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

      dispatchV2Event(event, localQueryClient)

      const invalidateCalls = spy.mock.calls

      // Should invalidate project workflow
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('workflow')
      )).toBe(true)

      // Should NOT invalidate ticket-specific queries
      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('tickets') &&
        JSON.stringify(call[0].queryKey).includes('status')
      )).toBe(false)

      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('tickets') &&
        JSON.stringify(call[0].queryKey).includes('list')
      )).toBe(false)

      expect(invalidateCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('daily-stats')
      )).toBe(false)
    })

    it('orchestration events invalidate workflow queries for both ticket and project scope', () => {
      const ticketEvent: WSEventV2 = {
        type: 'orchestration.completed',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-15T00:00:00Z',
      }

      const projectEvent: WSEventV2 = {
        type: 'orchestration.completed',
        project_id: 'proj1',
        ticket_id: '',
        timestamp: '2026-02-15T00:00:01Z',
      }

      const ticketQC = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const projectQC = new QueryClient({ defaultOptions: { queries: { retry: false } } })

      const ticketSpy = vi.spyOn(ticketQC, 'invalidateQueries')
      const projectSpy = vi.spyOn(projectQC, 'invalidateQueries')

      dispatchV2Event(ticketEvent, ticketQC)
      dispatchV2Event(projectEvent, projectQC)

      // Both should invalidate workflow queries
      expect(ticketSpy).toHaveBeenCalled()
      expect(projectSpy).toHaveBeenCalled()

      const ticketCalls = ticketSpy.mock.calls
      const projectCalls = projectSpy.mock.calls

      expect(ticketCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('workflow')
      )).toBe(true)

      expect(projectCalls.some((call: any) =>
        JSON.stringify(call[0].queryKey).includes('workflow')
      )).toBe(true)
    })

    it('multiple sequential orchestration events trigger invalidations correctly', () => {
      const events: WSEventV2[] = [
        {
          type: 'orchestration.started',
          project_id: 'proj1',
          ticket_id: 'tick1',
          timestamp: '2026-02-15T00:00:00Z',
        },
        {
          type: 'orchestration.completed',
          project_id: 'proj1',
          ticket_id: 'tick1',
          timestamp: '2026-02-15T00:00:10Z',
        },
      ]

      const localQueryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
      const spy = vi.spyOn(localQueryClient, 'invalidateQueries')

      events.forEach(event => {
        dispatchV2Event(event, localQueryClient)
      })

      // Both events should have triggered invalidations
      expect(spy).toHaveBeenCalled()
    })
  })
})
