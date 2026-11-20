import { describe, it, expect, vi, beforeEach } from 'vitest'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { MemoryRouter, Route, Routes } from 'react-router-dom'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { EditTicketPage } from './EditTicketPage'
import * as ticketsApi from '@/api/tickets'
import { ApiError } from '@/api/client'
import type { TicketWithDeps } from '@/types/ticket'

const mockNavigate = vi.fn()

vi.mock('react-router-dom', async () => {
  const actual = await vi.importActual('react-router-dom')
  return { ...actual, useNavigate: () => mockNavigate }
})

vi.mock('@/stores/projectStore', () => ({
  useProjectStore: (selector: (s: { currentProject: string; projectsLoaded: boolean }) => unknown) =>
    selector({ currentProject: 'test-project', projectsLoaded: true }),
}))

vi.mock('@/api/tickets', async () => {
  const actual = await vi.importActual('@/api/tickets')
  return { ...actual, getTicket: vi.fn(), updateTicket: vi.fn(), listTickets: vi.fn() }
})

function makeTicket(overrides: Partial<TicketWithDeps> = {}): TicketWithDeps {
  return {
    id: 'TICKET-1',
    title: 'Child ticket',
    description: 'desc',
    status: 'open',
    priority: 3,
    issue_type: 'task',
    created_at: '2026-01-01T00:00:00Z',
    updated_at: '2026-01-01T00:00:00Z',
    closed_at: null,
    created_by: 'tester',
    close_reason: null,
    blockers: [],
    blocks: [],
    ...overrides,
  }
}

const epicA = makeTicket({ id: 'epic-a', title: 'Epic A', issue_type: 'epic' })
const epicB = makeTicket({ id: 'epic-b', title: 'Epic B', issue_type: 'epic' })

function renderPage() {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false }, mutations: { retry: false } },
  })
  return render(
    <QueryClientProvider client={queryClient}>
      <MemoryRouter initialEntries={['/tickets/TICKET-1/edit']}>
        <Routes>
          <Route path="/tickets/:id/edit" element={<EditTicketPage />} />
        </Routes>
      </MemoryRouter>
    </QueryClientProvider>
  )
}

async function openParentDropdown(user: ReturnType<typeof userEvent.setup>) {
  const btn = (await screen.findByText('epic-a - Epic A')).closest('button')!
  await user.click(btn)
}

const submit = (user: ReturnType<typeof userEvent.setup>) =>
  user.click(screen.getByRole('button', { name: /update ticket/i }))

describe('EditTicketPage parent_ticket_id', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(ticketsApi.getTicket).mockResolvedValue(makeTicket({ parent_ticket_id: 'epic-a' }))
    vi.mocked(ticketsApi.listTickets).mockResolvedValue({
      tickets: [epicA, epicB],
      total_count: 2,
      page: 1,
      per_page: 20,
      total_pages: 1,
    })
    vi.mocked(ticketsApi.updateTicket).mockResolvedValue(makeTicket())
  })

  it('omits parent_ticket_id when the parent is unchanged', async () => {
    const user = userEvent.setup()
    renderPage()
    const title = await screen.findByDisplayValue('Child ticket')
    await screen.findByText('epic-a - Epic A')
    await user.clear(title)
    await user.type(title, 'Renamed')
    await submit(user)

    await waitFor(() => expect(ticketsApi.updateTicket).toHaveBeenCalledTimes(1))
    const data = vi.mocked(ticketsApi.updateTicket).mock.calls[0][1]
    expect(data.title).toBe('Renamed')
    expect(data).not.toHaveProperty('parent_ticket_id')
  })

  it('sends empty string when None is selected', async () => {
    const user = userEvent.setup()
    renderPage()
    await openParentDropdown(user)
    await user.click(screen.getAllByText('None')[0])
    await submit(user)

    await waitFor(() => expect(ticketsApi.updateTicket).toHaveBeenCalledTimes(1))
    expect(vi.mocked(ticketsApi.updateTicket).mock.calls[0][1].parent_ticket_id).toBe('')
  })

  it('sends the new id when another epic is selected', async () => {
    const user = userEvent.setup()
    renderPage()
    await openParentDropdown(user)
    await user.click(screen.getByText('epic-b - Epic B'))
    await submit(user)

    await waitFor(() => expect(ticketsApi.updateTicket).toHaveBeenCalledTimes(1))
    expect(vi.mocked(ticketsApi.updateTicket).mock.calls[0][1].parent_ticket_id).toBe('epic-b')
  })

  it('shows server validation message and does not navigate on 400', async () => {
    const user = userEvent.setup()
    vi.mocked(ticketsApi.updateTicket).mockRejectedValue(
      new ApiError(400, 'setting parent epic-b would create a cycle')
    )
    renderPage()
    await openParentDropdown(user)
    await user.click(screen.getByText('epic-b - Epic B'))
    await submit(user)

    expect(await screen.findByText(/would create a cycle/)).toBeInTheDocument()
    expect(mockNavigate).not.toHaveBeenCalled()
  })
})
