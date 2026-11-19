import { describe, it, expect, vi, beforeEach } from 'vitest'
import { renderHook, act, waitFor } from '@testing-library/react'
import { QueryClient } from '@tanstack/react-query'
import { useNotificationInbox } from './useNotificationInbox'
import * as api from '@/api/notificationInbox'
import type { InboxNotification, NotificationInbox } from '@/api/notificationInbox'
import { createWrapper } from '@/test/utils'
import { useConnectionsStore } from '@/stores/connectionsStore'
import { useProjectStore } from '@/stores/projectStore'

vi.mock('@/api/notificationInbox')

const make = (id: string, read_at: string | null = null): InboxNotification => ({
  id, project_id: '', ticket_id: '', workflow_id: '', event_type: 'agent.completed',
  payload: {}, created_at: '2026-01-01T00:00:00Z', read_at,
})

const conn = () => useConnectionsStore.getState().activeId
const listKey = () => ['notification-inbox', conn(), 'project', 'p1', 0, 'all']
const itemKey = (id: string) => ['notification-inbox', conn(), 'project', 'p1', 'item', id]

let client: QueryClient
let n1: InboxNotification, n2: InboxNotification, n3: InboxNotification, list: NotificationInbox

function setup() {
  client = new QueryClient({ defaultOptions: { queries: { retry: false }, mutations: { retry: false } } })
  n1 = make('n1'); n2 = make('n2'); n3 = make('n3', '2026-01-01T00:00:00Z')
  list = { notifications: [n1, n2, n3], unread: 2, total: 3 }
  client.setQueryData(listKey(), list)
  client.setQueryData(itemKey('n1'), n1)
  client.setQueryData(itemKey('n2'), n2)
  // Disabled query (no project) so only the cache patch is observed.
  useProjectStore.setState({ currentProject: '' })
  return renderHook(() => useNotificationInbox(false), { wrapper: createWrapper(client) })
}

const getList = () => client.getQueryData<NotificationInbox>(listKey())!

beforeEach(() => {
  vi.clearAllMocks()
})

describe('useNotificationInbox markRead optimistic update', () => {
  it('patches the target row and item entry, decrements unread, keeps other rows identical', async () => {
    vi.mocked(api.markInboxRead).mockReturnValue(new Promise(() => {}))
    const { result } = setup()
    act(() => result.current.markRead.mutate('n1'))
    await waitFor(() => expect(getList().notifications[0].read_at).toBeTruthy())
    const l = getList()
    expect(l.unread).toBe(1)
    expect(l.notifications[1]).toBe(n2)
    expect(l.notifications[2]).toBe(n3)
    expect(client.getQueryData<InboxNotification>(itemKey('n1'))!.read_at).toBeTruthy()
    expect(client.getQueryData(itemKey('n2'))).toBe(n2)
  })

  it('does not decrement unread for an already-read row', async () => {
    vi.mocked(api.markInboxRead).mockReturnValue(new Promise(() => {}))
    const { result } = setup()
    act(() => result.current.markRead.mutate('n3'))
    await waitFor(() => expect(result.current.markRead.isPending).toBe(true))
    expect(getList()).toBe(list)
  })

  it('mark all (undefined) reads every row and zeroes unread on list and items', async () => {
    vi.mocked(api.markInboxRead).mockReturnValue(new Promise(() => {}))
    const { result } = setup()
    act(() => result.current.markRead.mutate(undefined))
    await waitFor(() => expect(getList().unread).toBe(0))
    expect(getList().notifications.every((n) => n.read_at)).toBe(true)
    expect(getList().notifications[2]).toBe(n3)
    expect(client.getQueryData<InboxNotification>(itemKey('n2'))!.read_at).toBeTruthy()
  })

  it('rolls back to the snapshot when the mutation fails', async () => {
    vi.mocked(api.markInboxRead).mockRejectedValue(new Error('boom'))
    const { result } = setup()
    act(() => result.current.markRead.mutate('n1'))
    await waitFor(() => expect(result.current.markRead.isError).toBe(true))
    await waitFor(() => expect(getList().notifications[0].read_at).toBeNull())
    expect(getList().unread).toBe(2)
    expect(client.getQueryData<InboxNotification>(itemKey('n1'))!.read_at).toBeNull()
  })
})
