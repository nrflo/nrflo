import { useState, useEffect, useMemo, useCallback } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { NotificationRow } from './NotificationRow'
import { Bell } from 'lucide-react'
import { Button } from '@/components/ui/Button'
import { useNotificationInbox, useInboxNotification } from '@/hooks/useNotificationInbox'
import { useConnectionsStore } from '@/stores/connectionsStore'
import { useProjectStore } from '@/stores/projectStore'
import { INBOX_PAGE_SIZE, type InboxNotification, type InboxStatus } from '@/api/notificationInbox'

const emptyText: Record<InboxStatus, string> = {
  all: 'No notifications yet.',
  unread: 'No unread notifications.',
  read: 'No read notifications.',
}

export function NotificationInbox({ global = false, selectedId }: { global?: boolean; selectedId?: string }) {
  const [offset, setOffset] = useState(0)
  const [params, setParams] = useSearchParams()
  const statusParam = params.get('status')
  const status: InboxStatus = statusParam === 'unread' || statusParam === 'read' ? statusParam : 'all'
  const changeStatus = (next: InboxStatus) => {
    setParams((prev) => {
      if (next === 'all') prev.delete('status')
      else prev.set('status', next)
      return prev
    }, { replace: true })
    setOffset(0)
  }
  const { data, isPending, error, markRead } = useNotificationInbox(global, offset, status)
  // A page emptied by marking items read (or WS updates) steps back to the last valid page.
  useEffect(() => {
    if (data && data.notifications.length === 0 && offset > 0) {
      setOffset(data.total > 0 ? Math.floor((data.total - 1) / INBOX_PAGE_SIZE) * INBOX_PAGE_SIZE : 0)
    }
  }, [data, offset])
  const selected = useInboxNotification(global, selectedId)
  const connection = useConnectionsStore((s) => s.activeId)
  const listed = data?.notifications
  const selectedItem = selected.data
  const notifications = useMemo(
    () => selectedItem ? [selectedItem, ...(listed ?? []).filter((n) => n.id !== selectedItem.id)] : listed,
    [listed, selectedItem],
  )
  const navigate = useNavigate()
  const onOpen = useCallback((n: InboxNotification) => {
    if (n.project_id) useProjectStore.getState().setCurrentProject(n.project_id)
    navigate(n.ticket_id ? `/tickets/${encodeURIComponent(n.ticket_id)}?tab=workflow` : '/project-workflows')
  }, [navigate])
  const { mutate: markReadMutate } = markRead
  const onMarkRead = useCallback((id: string) => markReadMutate(id), [markReadMutate])

  return (
    <div className="space-y-4">
      <div className="flex items-center justify-between gap-4">
        <div>
          <h2 className="flex items-center gap-2 text-lg font-semibold"><Bell className="h-5 w-5" />Notifications {data && <span className="text-amber-600">({data.unread} unread)</span>}</h2>
          <p className="text-sm text-muted-foreground">{global ? 'All projects and general notifications.' : 'Notifications for the selected project.'} Notifications are saved here automatically, alongside Telegram, Slack, and script deliveries.</p>
        </div>
        <div className="flex shrink-0 items-center gap-2">
          <div role="group" aria-label="Filter notifications" className="flex items-center gap-1">
            {(['all', 'unread', 'read'] as const).map((s) => (
              <Button key={s} size="sm" variant={status === s ? 'default' : 'outline'} aria-pressed={status === s} onClick={() => changeStatus(s)}>
                {s === 'all' ? 'All' : s === 'unread' ? 'Unread' : 'Read'}
              </Button>
            ))}
          </div>
          <Button variant="outline" disabled={!data?.unread || markRead.isPending} onClick={() => markRead.mutate(undefined)}>Mark all read</Button>
        </div>
      </div>
      {(error || markRead.error || selected.error) && <p role="alert" className="text-destructive">{(error || markRead.error || selected.error)?.message}</p>}
      {isPending && <p className="text-muted-foreground">Loading notifications…</p>}
      {data?.total === 0 && <p className="py-8 text-center text-muted-foreground">{emptyText[status]}</p>}
      <div className="space-y-2">
        {notifications?.map((n) => (
          <NotificationRow
            key={n.id}
            n={n}
            selected={n.id === selectedId}
            connection={connection}
            markReadPending={markRead.isPending && (markRead.variables === n.id || markRead.variables === undefined)}
            onMarkRead={onMarkRead}
            onOpen={onOpen}
          />
        ))}
      </div>
      {data && data.total > INBOX_PAGE_SIZE && <div className="flex items-center justify-end gap-3">
        <Button variant="outline" disabled={offset === 0} onClick={() => setOffset(Math.max(0, offset - INBOX_PAGE_SIZE))}>Previous</Button>
        <span className="text-sm text-muted-foreground">{offset + 1}–{Math.min(offset + INBOX_PAGE_SIZE, data.total)} of {data.total}</span>
        <Button variant="outline" disabled={offset + INBOX_PAGE_SIZE >= data.total} onClick={() => setOffset(offset + INBOX_PAGE_SIZE)}>Next</Button>
      </div>}
    </div>
  )
}
