import { describe, it, expect } from 'vitest'
import { QueryClient } from '@tanstack/react-query'
import { dispatchV2Event } from './useWSReducer'
import type { WSEventV2 } from './useWSProtocol'

function ev(type: string, data?: Record<string, unknown>): WSEventV2 {
  return { type, project_id: 'p', ticket_id: '', timestamp: '2026-01-01T00:00:00Z', data } as WSEventV2
}

function seeded(keys: unknown[][]) {
  const qc = new QueryClient()
  for (const k of keys) qc.setQueryData(k, 1)
  return qc
}

const invalidated = (qc: QueryClient, k: unknown[]) => qc.getQueryState(k)?.isInvalidated

describe('useWSReducer — previously mismatched keys', () => {
  it('notification.delivered invalidates deliveries for any channel, even without channel_id', () => {
    const keys = [['notification-deliveries', 'ch1'], ['notification-deliveries', 'ch2', 50]]
    const qc = seeded(keys)
    dispatchV2Event(ev('notification.delivered'), qc)
    for (const k of keys) expect(invalidated(qc, k)).toBe(true)
  })

  it.each(['agent_def.updated', 'workflow_def.created'])(
    '%s invalidates workflow agents/defs queries under [workflows]',
    (type) => {
      const keys = [['workflows', 'defs'], ['workflows', 'wf1', 'agents'], ['workflow-defs']]
      const qc = seeded(keys)
      dispatchV2Event(ev(type), qc)
      for (const k of keys) expect(invalidated(qc, k)).toBe(true)
    },
  )
})
