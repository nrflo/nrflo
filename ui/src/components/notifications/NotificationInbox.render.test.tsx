import { describe, it, expect, vi, beforeEach } from 'vitest'
import { screen, waitFor, fireEvent } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter } from 'react-router-dom'
import { NotificationInbox } from './NotificationInbox'
import * as api from '@/api/notificationInbox'
import type { InboxNotification } from '@/api/notificationInbox'
import { renderWithQuery } from '@/test/utils'
import { RenderedMarkdown } from '@/components/ui/RenderedMarkdown'

vi.mock('@/api/notificationInbox')
vi.mock('@/components/ui/RenderedMarkdown', () => ({
  RenderedMarkdown: vi.fn(({ content }: { content: string }) => <div>{content}</div>),
}))

function make(id: string, overrides: Partial<InboxNotification> = {}): InboxNotification {
  return {
    id, project_id: '', ticket_id: '', workflow_id: '', event_type: 'orchestration.completed',
    payload: { reason: `reason-${id}` }, created_at: '2026-01-01T00:00:00Z', read_at: null, ...overrides,
  }
}

const renderCount = (text: string) =>
  vi.mocked(RenderedMarkdown).mock.calls.filter(([props]) => (props as { content: string }).content === text).length

function renderInbox() {
  return renderWithQuery(
    <MemoryRouter initialEntries={['/notifications']}>
      <NotificationInbox global />
    </MemoryRouter>
  )
}

beforeEach(() => {
  vi.clearAllMocks()
  Element.prototype.scrollIntoView = vi.fn()
})

describe('NotificationInbox row rendering', () => {
  it('re-renders only the affected row after Mark read + refetch', async () => {
    let call = 0
    vi.mocked(api.listInbox).mockImplementation(async () => {
      call++
      return {
        notifications: [make('n1', call > 1 ? { read_at: '2026-01-02T00:00:00Z' } : {}), make('n2')],
        total: 2,
        unread: call > 1 ? 1 : 2,
      }
    })
    vi.mocked(api.markInboxRead).mockResolvedValue(undefined as never)
    const user = userEvent.setup()
    renderInbox()
    await screen.findByText('reason-n2')
    expect(screen.getAllByText('Unread', { selector: 'span' })).toHaveLength(2)
    const before = renderCount('reason-n2')

    await user.click(screen.getAllByRole('button', { name: 'Mark read' })[0])
    await waitFor(() => expect(api.listInbox).toHaveBeenCalledTimes(2))
    await waitFor(() => expect(screen.getAllByText('Unread', { selector: 'span' })).toHaveLength(1))
    expect(renderCount('reason-n2')).toBe(before)
  })

  it('mounts the Details payload only after the details element opens', async () => {
    vi.mocked(api.listInbox).mockResolvedValue({
      notifications: [make('n1', { payload: { marker: 'payload-marker' } })], total: 1, unread: 1,
    })
    renderInbox()
    await screen.findByText('Details')
    expect(screen.queryByText(/payload-marker/)).toBeNull()

    const details = screen.getByText('Details').closest('details')!
    details.open = true
    fireEvent(details, new Event('toggle'))
    expect(await screen.findByText(/payload-marker/)).toBeInTheDocument()
  })
})
