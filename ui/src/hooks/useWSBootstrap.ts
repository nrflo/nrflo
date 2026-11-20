import type { QueryClient } from '@tanstack/react-query'
import { useConnectionsStore } from '../stores/connectionsStore'

// Connection bootstrap helpers split out of useWebSocket.ts to stay under the
// file size ratchet — pure/one-shot logic with no hook state of its own.

export function getWebSocketUrl(): string {
  const active = useConnectionsStore.getState().active()
  const protocol = window.location.protocol === 'https:' ? 'wss:' : 'ws:'

  if (active.isLocal) {
    return `${protocol}//${window.location.host}/api/v1/ws`
  }

  const url = new URL(active.baseURL)
  const wsProtocol = url.protocol === 'https:' ? 'wss:' : 'ws:'
  const token = active.token ? `?token=${encodeURIComponent(active.token)}` : ''
  return `${wsProtocol}//${url.host}/api/v1/ws${token}`
}

// Every (re)connect: refetch active queries to catch up on missed events.
export function invalidateAllQueries(qc: QueryClient): void {
  qc.invalidateQueries()
}
