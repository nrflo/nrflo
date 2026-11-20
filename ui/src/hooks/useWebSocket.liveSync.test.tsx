vi.hoisted(() => {
  const data: Record<string, string> = {}
  Object.defineProperty(globalThis, 'localStorage', {
    value: {
      getItem: (k: string) => data[k] ?? null,
      setItem: (k: string, v: string) => { data[k] = v },
      removeItem: (k: string) => { delete data[k] },
      clear: () => { for (const k of Object.keys(data)) delete data[k] },
    },
    writable: true,
    configurable: true,
  })
})

import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest'
import { renderHook, act } from '@testing-library/react'
import type { ReactNode } from 'react'
import { QueryClientProvider } from '@tanstack/react-query'
import { useWebSocket } from './useWebSocket'
import { projectWorkflowKeys, ticketKeys } from './useTickets'
import { useConnectionsStore } from '../stores/connectionsStore'
import { createTestQueryClient } from '../test/utils'

class MockWS {
  static CONNECTING = 0
  static OPEN = 1
  static CLOSING = 2
  static CLOSED = 3
  url: string
  readyState = MockWS.CONNECTING
  onopen: (() => void) | null = null
  onclose: ((e: { code: number; reason: string }) => void) | null = null
  onerror: ((e: unknown) => void) | null = null
  onmessage: ((e: unknown) => void) | null = null
  close = vi.fn()
  send = vi.fn()
  constructor(url: string) {
    this.url = url
    wsInstances.push(this)
  }
}

const wsInstances: MockWS[] = []
const LOCAL = { id: 'local', name: 'Local', baseURL: '', isLocal: true }

function setup() {
  const qc = createTestQueryClient()
  const Wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={qc}>{children}</QueryClientProvider>
  )
  const spy = vi.spyOn(qc, 'invalidateQueries')
  const hook = renderHook(() => useWebSocket({ enabled: true }), { wrapper: Wrapper })
  return { qc, spy, ...hook }
}

function openSocket(idx: number) {
  wsInstances[idx].readyState = MockWS.OPEN
  wsInstances[idx].onopen?.()
}

function fireClose(idx: number) {
  wsInstances[idx].readyState = MockWS.CLOSED
  wsInstances[idx].onclose?.({ code: 1006, reason: '' })
}

describe('useWebSocket — live sync', () => {
  beforeEach(() => {
    wsInstances.length = 0
    sessionStorage.clear()
    global.WebSocket = MockWS as unknown as typeof WebSocket
    useConnectionsStore.setState({ list: [LOCAL], activeId: 'local' })
    vi.useFakeTimers()
    vi.spyOn(Math, 'random').mockReturnValue(0)
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
    sessionStorage.clear()
  })

  it('invalidates everything unfiltered on first open and after reconnect', () => {
    const { spy, unmount } = setup()
    act(() => { openSocket(0) })
    expect(spy).toHaveBeenCalledTimes(1)
    expect(spy.mock.calls[0]).toHaveLength(0)

    act(() => { fireClose(0) })
    act(() => { vi.advanceTimersByTime(35_000) })
    expect(wsInstances).toHaveLength(2)
    act(() => { openSocket(1) })
    expect(spy).toHaveBeenCalledTimes(2)
    expect(spy.mock.calls[1]).toHaveLength(0)
    unmount()
  })

  it('subscribe payloads carry only action, project_id and ticket_id', () => {
    const { result, unmount } = setup()
    act(() => { openSocket(0) })
    act(() => { result.current.subscribe('T-1') })
    const payloads = wsInstances[0].send.mock.calls.map((c) => JSON.parse(c[0]))
    expect(payloads).toHaveLength(1)
    expect(Object.keys(payloads[0]).sort()).toEqual(['action', 'project_id', 'ticket_id'])
    expect(payloads[0].action).toBe('subscribe')
    unmount()
  })

  it('idle socket is neither closed nor replaced after 120s', () => {
    const { unmount } = setup()
    act(() => { openSocket(0) })
    act(() => { vi.advanceTimersByTime(120_000) })
    expect(wsInstances[0].close).not.toHaveBeenCalled()
    expect(wsInstances).toHaveLength(1)
    unmount()
  })

  it('dispatches every event of a newline-batched frame', () => {
    const { spy, unmount } = setup()
    act(() => { openSocket(0) })
    spy.mockClear()
    const ev = (ticket: string) => JSON.stringify({
      type: 'workflow.updated', project_id: 'p', ticket_id: ticket, workflow: 'feature', timestamp: 't', data: {},
    })
    act(() => { wsInstances[0].onmessage?.({ data: `${ev('A')}\n${ev('B')}` }) })
    const keys = spy.mock.calls.map((c) => JSON.stringify((c[0] as { queryKey: unknown }).queryKey))
    expect(keys).toContain(JSON.stringify(ticketKeys.workflow('A')))
    expect(keys).toContain(JSON.stringify(ticketKeys.workflow('B')))
    unmount()
  })

  it('project-scope event right after open invalidates immediately', () => {
    const { spy, unmount } = setup()
    act(() => { openSocket(0) })
    spy.mockClear()
    act(() => {
      wsInstances[0].onmessage?.({ data: JSON.stringify({
        type: 'workflow.updated', project_id: 'p', ticket_id: '', workflow: 'wf', timestamp: 't', data: {},
      }) })
    })
    const keys = spy.mock.calls.map((c) => JSON.stringify((c[0] as { queryKey: unknown }).queryKey))
    expect(keys).toContain(JSON.stringify(projectWorkflowKeys.workflow('p')))
    unmount()
  })

  it('does not persist ws_last_seqs', () => {
    const { unmount } = setup()
    act(() => { openSocket(0) })
    act(() => {
      wsInstances[0].onmessage?.({ data: JSON.stringify({
        type: 'workflow.updated', project_id: 'p', ticket_id: 'A', workflow: 'f', timestamp: 't', data: {},
      }) })
    })
    expect(sessionStorage.getItem('ws_last_seqs')).toBeNull()
    unmount()
  })
})
