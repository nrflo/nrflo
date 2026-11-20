import { describe, it, expect, vi, beforeEach } from 'vitest'
import { QueryClient } from '@tanstack/react-query'
import { dispatchV2Event } from './useWSReducer'
import { modelKeys } from './useModels'
import type { WSEventV2 } from './useWSProtocol'

function makeModelEvent(type: string): WSEventV2 {
  return {
    type,
    project_id: '',
    ticket_id: '',
    timestamp: '2026-01-01T00:00:00Z',
    data: { model_id: 'custom-model' },
  } as WSEventV2
}

describe('useWSReducer - model.* events', () => {
  let queryClient: QueryClient
  let spy: ReturnType<typeof vi.spyOn>

  beforeEach(() => {
    queryClient = new QueryClient({ defaultOptions: { queries: { retry: false } } })
    spy = vi.spyOn(queryClient, 'invalidateQueries')
    sessionStorage.clear()
  })


  it.each(['model.created', 'model.updated', 'model.deleted'])(
    'invalidates the models list query for %s',
    (type) => {
      dispatchV2Event(makeModelEvent(type), queryClient)

      const expectedKey = JSON.stringify(modelKeys.list())
      expect(
        spy.mock.calls.some((call: any) => JSON.stringify(call[0].queryKey) === expectedKey)
      ).toBe(true)
    },
  )
})
