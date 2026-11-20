import type { QueryClient } from '@tanstack/react-query'
import type { WSEventV2 } from './useWSProtocol'
import type { WSEvent } from './useWebSocketTypes'
import { handleSessionScopedEvent } from './useWSSessionChannel'
import { dispatchV2Event } from './useWSReducer'
import { runningAgentsKeys } from './useRunningAgents'

const isDev = import.meta.env.DEV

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
    handleSessionScopedEvent(event, qc)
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
