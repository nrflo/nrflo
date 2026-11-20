import { describe, it, expect } from 'vitest'
import type { WSEventV2, WSSubscribeMessage } from './useWSProtocol'

describe('useWSProtocol', () => {
  describe('WSEventV2 type', () => {
    it('accepts event with all fields', () => {
      const event: WSEventV2 = {
        type: 'agent.started',
        project_id: 'proj1',
        ticket_id: 'tick1',
        workflow: 'feature',
        timestamp: '2026-02-14T00:00:00Z',
        session_id: 'sess1',
        data: { foo: 'bar' },
      }
      expect(event.data).toEqual({ foo: 'bar' })
    })

    it('accepts event with minimal required fields', () => {
      const event: WSEventV2 = {
        type: 'workflow.updated',
        project_id: 'proj1',
        ticket_id: 'tick1',
        timestamp: '2026-02-14T00:00:00Z',
      }
      expect(event.type).toBe('workflow.updated')
    })
  })

  describe('WSSubscribeMessage type', () => {
    it('accepts subscribe message', () => {
      const msg: WSSubscribeMessage = {
        action: 'subscribe',
        project_id: 'proj1',
        ticket_id: 'tick1',
      }
      expect(msg.action).toBe('subscribe')
    })

    it('accepts unsubscribe message', () => {
      const msg: WSSubscribeMessage = {
        action: 'unsubscribe',
        project_id: 'proj1',
        ticket_id: 'tick1',
      }
      expect(msg.action).toBe('unsubscribe')
    })
  })
})
