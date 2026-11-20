import { describe, it, expect, beforeEach, vi } from 'vitest'
import { QueryClient } from '@tanstack/react-query'
import { dispatchV2Event } from './useWSReducer'
import { ticketKeys, projectWorkflowKeys } from './useTickets'
import type { WSEventV2 } from './useWSProtocol'

const P = 'proj1'
const T = 'tick1'
const IID = 'inst-1'

const agent = (left: number) => ({ session_id: 's1', context_left: left })
const wfState = (left: number) => ({
  instance_id: IID,
  active_agents: { 'a:b': agent(left), other: { session_id: 's2', context_left: 5 } },
})

let qc: QueryClient
let spy: ReturnType<typeof vi.spyOn>

const ticketWfKey = [...ticketKeys.workflow(T), P] as const
const ticketAgentsKey = [...ticketKeys.agentSessions(T), undefined, P] as const
const projWfKey = projectWorkflowKeys.workflow(P)
const projSessKey = [...projectWorkflowKeys.agentSessions(P), IID] as const

function seed() {
  qc.setQueryData(ticketWfKey, { has_workflow: true, state: wfState(1), all_workflows: { [IID]: wfState(1) } })
  qc.setQueryData(ticketAgentsKey, { sessions: [{ id: 's1', workflow_instance_id: IID, context_left: 1 }] })
  qc.setQueryData(projWfKey, {
    pageParams: [],
    pages: [{ state: wfState(1), all_workflows: { [IID]: wfState(1) } }],
  })
  qc.setQueryData(projSessKey, { sessions: [{ id: 's1', context_left: 1 }] })
}

const ev = (type: string, o: Partial<WSEventV2> = {}): WSEventV2 => ({
  type,
  project_id: P,
  ticket_id: T,
  timestamp: '2026-01-01T00:00:00Z',
  ...o,
})
const ctx = (o: Partial<WSEventV2> = {}) =>
  ev('agent.context_updated', { data: { session_id: 's1', context_left: 42 }, ...o })

const invalidated = () => spy.mock.calls.map((c: any) => JSON.stringify(c[0].queryKey))
const isPrefix = (prefix: readonly unknown[], key: readonly unknown[]) =>
  prefix.length <= key.length && prefix.every((p, i) => JSON.stringify(p) === JSON.stringify(key[i]))

beforeEach(() => {
  qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  spy = vi.spyOn(qc, 'invalidateQueries')
})

describe('useWSReducerTelemetry', () => {
  it('context_updated patches every cached shape without invalidating', () => {
    seed()
    dispatchV2Event(ctx(), qc)
    dispatchV2Event(ctx({ ticket_id: '' }), qc)
    expect(spy).not.toHaveBeenCalled()

    const tw: any = qc.getQueryData(ticketWfKey)
    expect(tw.state.active_agents['a:b'].context_left).toBe(42)
    expect(tw.state.active_agents.other.context_left).toBe(5)
    expect(tw.all_workflows[IID].active_agents['a:b'].context_left).toBe(42)
    expect((qc.getQueryData(ticketAgentsKey) as any).sessions[0].context_left).toBe(42)

    const pw: any = qc.getQueryData(projWfKey)
    expect(pw.pages[0].state.active_agents['a:b'].context_left).toBe(42)
    expect(pw.pages[0].all_workflows[IID].active_agents['a:b'].context_left).toBe(42)
    expect((qc.getQueryData(projSessKey) as any).sessions[0].context_left).toBe(42)
  })

  it('context_updated reads session id from the envelope when data lacks it', () => {
    seed()
    dispatchV2Event(ctx({ session_id: 's1', data: { context_left: 7 } }), qc)
    expect((qc.getQueryData(ticketAgentsKey) as any).sessions[0].context_left).toBe(7)
  })

  it('context_updated keeps references of untouched entries', () => {
    seed()
    const before = qc.getQueryData(projSessKey)
    dispatchV2Event(ctx({ data: { session_id: 's2', context_left: 9 } }), qc)
    expect(qc.getQueryData(projSessKey)).toBe(before)
  })

  it('burst of telemetry never invalidates or marks workflow queries stale', () => {
    seed()
    for (let i = 0; i < 5; i++) {
      dispatchV2Event(ctx({ data: { session_id: 's1', context_left: i } }), qc)
      dispatchV2Event(ctx({ ticket_id: '', session_id: 's1' }), qc)
      dispatchV2Event(ev('findings.updated', { session_id: 's1', data: { agent_type: 'x', action: 'add' } }), qc)
      dispatchV2Event(ev('findings.updated', { ticket_id: '', data: { agent_type: 'x', action: 'add' } }), qc)
    }
    for (const call of spy.mock.calls as any[]) {
      const k = call[0].queryKey
      expect(isPrefix(k, ticketWfKey)).toBe(false)
      expect(isPrefix(k, projWfKey)).toBe(false)
    }
    expect(qc.getQueryState(ticketWfKey)?.isInvalidated).toBe(false)
    expect(qc.getQueryState(projWfKey)?.isInvalidated).toBe(false)
  })

  it('context_updated on an uncached session invalidates only agentSessions', () => {
    dispatchV2Event(ctx(), qc)
    dispatchV2Event(ctx({ ticket_id: '' }), qc)
    expect(invalidated()).toEqual([
      JSON.stringify(ticketKeys.agentSessions(T)),
      JSON.stringify(projectWorkflowKeys.agentSessions(P)),
    ])
  })

  it('findings.updated with a resolved instance invalidates only that instance key', () => {
    seed()
    dispatchV2Event(ev('findings.updated', { session_id: 's1', data: { agent_type: 'x', action: 'add' } }), qc)
    dispatchV2Event(ev('findings.updated', { ticket_id: '', session_id: 's1', data: { agent_type: 'x', action: 'add' } }), qc)
    expect(invalidated()).toEqual([
      JSON.stringify(ticketKeys.instanceFindings(T, IID)),
      JSON.stringify(projectWorkflowKeys.instanceFindings(P, IID)),
    ])
  })

  it('findings.updated resolves the instance from active_agents when sessions are uncached', () => {
    qc.setQueryData(ticketWfKey, { has_workflow: true, state: wfState(1) })
    dispatchV2Event(ev('findings.updated', { session_id: 's1', data: { agent_type: 'x', action: 'add' } }), qc)
    expect(invalidated()).toEqual([JSON.stringify(ticketKeys.instanceFindings(T, IID))])
  })

  it('findings.updated with an unresolved instance invalidates only the instance-findings prefix', () => {
    dispatchV2Event(ev('findings.updated', { session_id: 'nope', data: { agent_type: 'x', action: 'add' } }), qc)
    dispatchV2Event(ev('findings.updated', { ticket_id: '', data: { agent_type: 'x', action: 'add' } }), qc)
    expect(invalidated()).toEqual([
      JSON.stringify(ticketKeys.instanceFindingsAll(T)),
      JSON.stringify(projectWorkflowKeys.instanceFindingsAll(P)),
    ])
  })
})
