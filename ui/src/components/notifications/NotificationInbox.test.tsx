import { describe, it, expect, vi, beforeEach } from 'vitest'
import { screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, useLocation } from 'react-router-dom'
import { NotificationInbox } from './NotificationInbox'
import * as api from '@/api/notificationInbox'
import type { InboxNotification } from '@/api/notificationInbox'
import { renderWithQuery } from '@/test/utils'

vi.mock('@/api/notificationInbox')

function makeNotification(overrides: Partial<InboxNotification> = {}): InboxNotification {
  return {
    id: 'n1',
    project_id: '',
    ticket_id: '',
    workflow_id: '',
    event_type: 'orchestration.completed',
    payload: {},
    created_at: '2026-01-01T00:00:00Z',
    read_at: null,
    ...overrides,
  }
}

function page(total: number, notifications = [makeNotification()], unread = 3) {
  return { notifications, total, unread }
}

function Probe() {
  const loc = useLocation()
  return <div data-testid="search">{loc.search}</div>
}

function renderInbox(path = '/notifications', selectedId?: string) {
  return renderWithQuery(
    <MemoryRouter initialEntries={[path]}>
      <NotificationInbox global selectedId={selectedId} />
      <Probe />
    </MemoryRouter>
  )
}

const pressed = (name: string) => screen.getByRole('button', { name }).getAttribute('aria-pressed')

beforeEach(() => {
  vi.clearAllMocks()
  Element.prototype.scrollIntoView = vi.fn()
  vi.mocked(api.listInbox).mockResolvedValue(page(1))
})

describe('NotificationInbox status filter', () => {
  it('defaults to All and switches filter, updating URL and preserving other params', async () => {
    const user = userEvent.setup()
    renderInbox('/notifications?scope=all')
    await screen.findByText('Workflow completed')
    expect(api.listInbox).toHaveBeenCalledWith(true, 0, 'all')
    expect(pressed('All')).toBe('true')

    await user.click(screen.getByRole('button', { name: 'Unread' }))
    await waitFor(() => expect(api.listInbox).toHaveBeenCalledWith(true, 0, 'unread'))
    expect(pressed('Unread')).toBe('true')
    expect(pressed('All')).toBe('false')
    const search = new URLSearchParams(screen.getByTestId('search').textContent!)
    expect(search.get('status')).toBe('unread')
    expect(search.get('scope')).toBe('all')

    await user.click(screen.getByRole('button', { name: 'All' }))
    await waitFor(() => expect(new URLSearchParams(screen.getByTestId('search').textContent!).get('status')).toBeNull())
    expect(screen.getByTestId('search').textContent).toContain('scope=all')
  })

  it('reads initial status from URL and falls back to all for invalid values', async () => {
    const first = renderInbox('/notifications?status=read')
    await screen.findByText('Workflow completed')
    expect(api.listInbox).toHaveBeenCalledWith(true, 0, 'read')
    expect(pressed('Read')).toBe('true')
    first.unmount()

    vi.mocked(api.listInbox).mockClear()
    renderInbox('/notifications?status=bogus')
    await screen.findByText('Workflow completed')
    expect(api.listInbox).toHaveBeenCalledWith(true, 0, 'all')
    expect(api.listInbox).not.toHaveBeenCalledWith(true, 0, 'bogus')
    expect(pressed('All')).toBe('true')
  })

  it('resets offset to 0 when the filter changes', async () => {
    const user = userEvent.setup()
    vi.mocked(api.listInbox).mockResolvedValue(page(120))
    renderInbox()
    await screen.findByText('1–20 of 120')
    await user.click(screen.getByRole('button', { name: 'Next' }))
    await waitFor(() => expect(api.listInbox).toHaveBeenCalledWith(true, 20, 'all'))
    await user.click(screen.getByRole('button', { name: 'Read' }))
    await waitFor(() => expect(api.listInbox).toHaveBeenCalledWith(true, 0, 'read'))
  })

  it('steps back when a page beyond the end is empty', async () => {
    const user = userEvent.setup()
    vi.mocked(api.listInbox).mockImplementation(async (_g, offset = 0) =>
      offset === 0 ? page(120) : page(20, []),
    )
    renderInbox('/notifications?status=unread')
    await screen.findByText('1–20 of 120')
    await user.click(screen.getByRole('button', { name: 'Next' }))
    await waitFor(() => expect(api.listInbox).toHaveBeenCalledWith(true, 20, 'unread'))
    await waitFor(() => expect(vi.mocked(api.listInbox).mock.calls.filter((c) => c[1] === 0).length).toBeGreaterThan(1))
    await screen.findByText('Workflow completed')
  })

  it('paginates 21 items into two pages of 20', async () => {
    const user = userEvent.setup()
    vi.mocked(api.listInbox).mockResolvedValue(page(21))
    renderInbox()
    await screen.findByText('1–20 of 21')
    expect(screen.getByRole('button', { name: 'Previous' })).toBeDisabled()
    await user.click(screen.getByRole('button', { name: 'Next' }))
    await waitFor(() => expect(api.listInbox).toHaveBeenCalledWith(true, 20, 'all'))
    await screen.findByText('21–21 of 21')
    expect(screen.getByRole('button', { name: 'Next' })).toBeDisabled()
    await user.click(screen.getByRole('button', { name: 'Previous' }))
    await screen.findByText('1–20 of 21')
  })

  it('renders no pager for exactly 20 items', async () => {
    vi.mocked(api.listInbox).mockResolvedValue(page(20))
    renderInbox()
    await screen.findByText('Workflow completed')
    expect(screen.queryByRole('button', { name: 'Next' })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: 'Previous' })).not.toBeInTheDocument()
  })

  it.each([
    ['unread', 'No unread notifications.'],
    ['read', 'No read notifications.'],
    ['all', 'No notifications yet.'],
  ])('shows empty text for %s', async (status, text) => {
    vi.mocked(api.listInbox).mockResolvedValue(page(0, [], 0))
    renderInbox(`/notifications?status=${status}`)
    expect(await screen.findByText(text)).toBeInTheDocument()
  })

  it('keeps the selected notification pinned even when filtered out', async () => {
    vi.mocked(api.listInbox).mockResolvedValue(page(0, [], 0))
    vi.mocked(api.getInboxNotification).mockResolvedValue(
      makeNotification({ id: 'pinned', event_type: 'orchestration.failed', read_at: '2026-01-02T00:00:00Z' }),
    )
    renderInbox('/notifications?status=unread', 'pinned')
    expect(await screen.findByText('Workflow failed')).toBeInTheDocument()
    expect(api.getInboxNotification).toHaveBeenCalledWith(true, 'pinned')
  })

  it('header unread count uses unfiltered unread, not total', async () => {
    vi.mocked(api.listInbox).mockResolvedValue(page(1, [makeNotification()], 7))
    renderInbox('/notifications?status=read')
    expect(await screen.findByText('(7 unread)')).toBeInTheDocument()
  })
})
