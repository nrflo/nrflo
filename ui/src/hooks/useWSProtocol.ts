import type { WSEventType } from './useWebSocket'

// Server event envelope. Must match be/internal/ws/protocol.go.
export interface WSEventV2 {
  type: WSEventType
  project_id: string
  ticket_id: string
  workflow?: string
  timestamp: string
  session_id?: string
  data?: Record<string, unknown>
}

// Client → server message. project_id/ticket_id are required for
// 'subscribe'/'unsubscribe'; session_id is required for
// 'subscribe_session'/'unsubscribe_session' (session channel — ephemeral,
// authorized server-side; see hooks/CLAUDE.md).
export interface WSSubscribeMessage {
  action: 'subscribe' | 'unsubscribe' | 'subscribe_session' | 'unsubscribe_session'
  project_id?: string
  ticket_id?: string
  session_id?: string
}
