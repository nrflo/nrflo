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
  binaryType = 'blob'
  close = vi.fn()
  send = vi.fn()
  constructor(url: string) {
    this.url = url
    wsInstances.push(this)
  }
}

const wsInstances: MockWS[] = []
const LOCAL = { id: 'local', name: 'Local', baseURL: '', isLocal: true }

describe('useWebSocket — focus and reconnect invalidation', () => {
  let origWS: typeof WebSocket
  const qc = createTestQueryClient()
  const wrapper = ({ children }: { children: ReactNode }) => (
    <QueryClientProvider client={qc}>{children}</QueryClientProvider>
  )

  beforeEach(() => {
    wsInstances.length = 0
    sessionStorage.clear()
    origWS = global.WebSocket
    global.WebSocket = MockWS as unknown as typeof WebSocket
    useConnectionsStore.setState({ list: [LOCAL], activeId: 'local' })
    vi.useFakeTimers()
    vi.spyOn(Math, 'random').mockReturnValue(0)
    Object.defineProperty(document, 'visibilityState', { value: 'visible', configurable: true })
  })

  afterEach(() => {
    vi.useRealTimers()
    vi.restoreAllMocks()
    global.WebSocket = origWS
    sessionStorage.clear()
  })

  it('visibilitychange while OPEN neither reconnects nor invalidates', () => {
    const spy = vi.spyOn(qc, 'invalidateQueries')
    const { unmount } = renderHook(() => useWebSocket({ enabled: true }), { wrapper })

    wsInstances[0].readyState = MockWS.OPEN
    act(() => { wsInstances[0].onopen?.() })
    spy.mockClear()

    act(() => { document.dispatchEvent(new Event('visibilitychange')) })
    expect(wsInstances).toHaveLength(1)
    expect(spy).not.toHaveBeenCalled()
    unmount()
  })

  it('reconnect after visibilitychange invalidates all queries exactly once on onopen', () => {
    const spy = vi.spyOn(qc, 'invalidateQueries')
    const { unmount } = renderHook(() => useWebSocket({ enabled: true }), { wrapper })

    act(() => {
      wsInstances[0].readyState = MockWS.CLOSED
      wsInstances[0].onclose?.({ code: 1006, reason: '' })
    })
    act(() => { document.dispatchEvent(new Event('visibilitychange')) })
    expect(wsInstances).toHaveLength(2)

    spy.mockClear()
    wsInstances[1].readyState = MockWS.OPEN
    act(() => { wsInstances[1].onopen?.() })
    expect(spy).toHaveBeenCalledTimes(1)
    expect(spy).toHaveBeenCalledWith()
    unmount()
  })
})
