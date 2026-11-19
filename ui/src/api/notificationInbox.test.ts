import { describe, it, expect, vi, beforeEach } from 'vitest'
import { listInbox } from './notificationInbox'
import * as client from './client'

vi.mock('./client')

describe('listInbox', () => {
  beforeEach(() => {
    vi.clearAllMocks()
    vi.mocked(client.apiGet).mockResolvedValue({ notifications: [], unread: 0, total: 0 })
  })

  it('requests pages of 20 for project and global scope', async () => {
    await listInbox(false)
    expect(client.apiGet).toHaveBeenLastCalledWith('/api/v1/notifications?limit=20&offset=0&status=all')
    await listInbox(true, 40, 'unread')
    expect(client.apiGet).toHaveBeenLastCalledWith('/api/v1/notifications/global?limit=20&offset=40&status=unread')
  })
})
