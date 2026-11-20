import type { QueryClient } from '@tanstack/react-query'
import type { WSEventV2 } from './useWSProtocol'
import type { WSEvent } from './useWebSocketTypes'
import { handleSessionScopedEvent } from './useWSSessionChannel'
import { dispatchV2Event } from './useWSReducer'
import { runningAgentsKeys } from './useRunningAgents'

const isDev = import.meta.env.DEV

// Session-stamped telemetry that still needs the reducer's cache patching.
const REDUCER_SESSION_EVENTS = new Set(['agent.context_updated', 'findings.updated'])

export function handleIncomingEvent(
  event: WSEventV2,
  qc: QueryClient,
  onEvent: ((event: WSEvent) => void) | undefined,
) {
  if (isDev) {
    console.debug('[ws] event:', event.type, event.ticket_id, event.data)
  }

  onEvent?.(event as WSEvent)

  if (event.type === 'global.notifications') {
    qc.invalidateQueries({ queryKey: ['notification-inbox'] })
    return
  }

  // Ephemeral session-channel events are routed before the reducer — see
  // useWSSessionChannel.ts and the global.running_agents return below.
  if (event.session_id) {
    if (REDUCER_SESSION_EVENTS.has(event.type)) dispatchV2Event(event, qc)
    else handleSessionScopedEvent(event, qc)
    return
  }

  // Handle test echo
  if (event.type === 'test.echo') {
    console.log('[ws] TEST BROADCAST RECEIVED:', event)
    return
  }

  // Handle global running agents signal (no subscription scope)
  if (event.type === 'global.running_agents') {
    qc.invalidateQueries({ queryKey: runningAgentsKeys.all })
    return
  }

  dispatchV2Event(event, qc)
}
