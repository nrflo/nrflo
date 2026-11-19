import { memo, useEffect, useRef, useState } from 'react'
import { Link } from 'react-router-dom'
import { NotificationContent } from './NotificationContent'
import { Button } from '@/components/ui/Button'
import type { InboxNotification } from '@/api/notificationInbox'

const labels: Record<string, string> = {
  'orchestration.completed': 'Workflow completed',
  'orchestration.failed': 'Workflow failed',
  'agent.completed': 'Agent failed',
  'agent.context_saving': 'Agent saving context',
  'agent.stall_restart': 'Stalled agent restarting',
}

interface NotificationRowProps {
  n: InboxNotification
  selected: boolean
  connection: string
  markReadPending: boolean
  onMarkRead: (id: string) => void
  onOpen: (n: InboxNotification) => void
}

function NotificationRowInner({ n, selected, connection, markReadPending, onMarkRead, onOpen }: NotificationRowProps) {
  const node = useRef<HTMLElement | null>(null)
  const [detailsOpen, setDetailsOpen] = useState(false)
  useEffect(() => {
    if (selected) node.current?.scrollIntoView?.({ block: 'center' })
  }, [selected])

  return (
    <article ref={node} id={`notification-${n.id}`} tabIndex={-1} className={`rounded-lg border p-4 ${selected ? 'ring-2 ring-primary' : ''} ${n.read_at ? 'border-border' : 'border-amber-400 bg-amber-500/5'}`}>
      <div className="flex flex-col sm:flex-row items-start justify-between gap-3">
        <div className="min-w-0 space-y-1">
          <h3 className="font-medium">{labels[n.event_type] ?? n.event_type}{!n.read_at && <span className="ml-2 text-xs text-amber-600">Unread</span>}</h3>
          <p className="text-xs text-muted-foreground">{[n.payload.project_name || n.project_id || 'General', n.ticket_id, n.workflow_id, n.payload.agent_type].filter(Boolean).join(' · ')} · {new Date(n.created_at).toLocaleString()}</p>
          <NotificationContent value={n.payload.workflow_final_result || n.payload.reason || n.payload.error} />
          <details className="text-xs text-muted-foreground" onToggle={(e) => setDetailsOpen(e.currentTarget.open)}>
            <summary className="cursor-pointer">Details</summary>
            {detailsOpen && <NotificationContent value={n.payload} />}
          </details>
        </div>
        <div className="flex shrink-0 items-center gap-2">
          <Link className="text-xs text-primary underline" to={`/notifications?${new URLSearchParams({ scope: 'all', id: n.id, connection })}`}>Link</Link>
          {(n.ticket_id || n.workflow_id) && <Button variant="outline" size="sm" onClick={() => onOpen(n)}>Open</Button>}
          {!n.read_at && <Button variant="ghost" size="sm" disabled={markReadPending} onClick={() => onMarkRead(n.id)}>Mark read</Button>}
        </div>
      </div>
    </article>
  )
}

export const NotificationRow = memo(NotificationRowInner)
