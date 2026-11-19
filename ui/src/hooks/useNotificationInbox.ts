import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { listInbox, markInboxRead, getInboxNotification, type InboxStatus, type InboxNotification, type NotificationInbox } from '@/api/notificationInbox'
import { useProjectStore } from '@/stores/projectStore'
import { useConnectionsStore } from '@/stores/connectionsStore'

const INBOX_KEY = ['notification-inbox']

// Cache holds both list-shaped ({notifications, unread}) and item-shaped ({id}) entries; id undefined = mark all.
function patchRead(old: unknown, id: string | undefined, now: string): unknown {
  if (!old || typeof old !== 'object') return old
  const data = old as Partial<NotificationInbox> & Partial<InboxNotification>
  if (Array.isArray(data.notifications)) {
    let newlyRead = 0
    const notifications = data.notifications.map((n) => {
      if ((id !== undefined && n.id !== id) || n.read_at) return n
      newlyRead++
      return { ...n, read_at: now }
    })
    if (newlyRead === 0 && id !== undefined) return old
    const unread = id === undefined ? 0 : Math.max(0, (data.unread ?? 0) - newlyRead)
    return { ...data, notifications, unread }
  }
  if (typeof data.id === 'string' && (id === undefined || data.id === id) && !data.read_at) {
    return { ...data, read_at: now }
  }
  return old
}

export function useNotificationInbox(global: boolean, offset = 0, status: InboxStatus = 'all') {
  const project = useProjectStore((s) => s.currentProject)
  const connection = useConnectionsStore((s) => s.activeId)
  const queryClient = useQueryClient()
  const query = useQuery({
    queryKey: ['notification-inbox', connection, global ? 'global' : 'project', global ? '' : project, offset, status],
    queryFn: () => listInbox(global, offset, status),
    enabled: global || !!project,
  })
  const markRead = useMutation({
    mutationFn: (id?: string) => markInboxRead(global, id),
    onMutate: async (id) => {
      await queryClient.cancelQueries({ queryKey: INBOX_KEY })
      const snapshot = queryClient.getQueriesData({ queryKey: INBOX_KEY })
      const now = new Date().toISOString()
      queryClient.setQueriesData({ queryKey: INBOX_KEY }, (old: unknown) => patchRead(old, id, now))
      return { snapshot }
    },
    onError: (_err, _id, ctx) => {
      ctx?.snapshot.forEach(([key, data]) => queryClient.setQueryData(key, data))
    },
    onSettled: () => queryClient.invalidateQueries({ queryKey: INBOX_KEY }),
  })
  return { ...query, markRead }
}

export function useInboxNotification(global: boolean, id?: string) {
  const project = useProjectStore((s) => s.currentProject)
  const connection = useConnectionsStore((s) => s.activeId)
  return useQuery({
    queryKey: ['notification-inbox', connection, global ? 'global' : 'project', global ? '' : project, 'item', id],
    queryFn: () => getInboxNotification(global, id!),
    enabled: !!id && (global || !!project),
  })
}
