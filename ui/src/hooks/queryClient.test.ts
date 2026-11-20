import { describe, it, expect, vi, afterEach } from 'vitest'
import { QueryObserver, focusManager } from '@tanstack/react-query'
import { createQueryClient, NON_WS_STALE_TIME } from './queryClient'
import { settingsKeys } from '@/api/settings'
import { gitKeys } from './useGitCommits'
import { consoleChatKeys } from './useConsoleChats'
import { ticketKeys } from './useTickets'

afterEach(() => {
  focusManager.setFocused(undefined)
})

describe('createQueryClient', () => {
  it('defaults to Infinity staleTime with no focus/reconnect refetch', () => {
    const q = createQueryClient().getDefaultOptions().queries
    expect(q?.staleTime).toBe(Infinity)
    expect(q?.refetchOnWindowFocus).toBe(false)
    expect(q?.refetchOnReconnect).toBe(false)
  })

  it('gives non-WS-covered keys a finite staleTime', () => {
    const qc = createQueryClient()
    for (const key of [
      settingsKeys.global(),
      gitKeys.list('p', 1, 20),
      consoleChatKeys.list(),
      ticketKeys.search('q'),
    ]) {
      expect(qc.getQueryDefaults(key).staleTime).toBe(NON_WS_STALE_TIME)
    }
    expect(qc.getQueryDefaults(ticketKeys.workflow('T')).staleTime).toBeUndefined()
  })

  it('does not refetch on focus; invalidateQueries refetches once', async () => {
    const qc = createQueryClient()
    const queryFn = vi.fn().mockResolvedValue('x')
    const observer = new QueryObserver(qc, { queryKey: ['ws-covered'], queryFn })
    const unsub = observer.subscribe(() => {})
    await vi.waitFor(() => expect(queryFn).toHaveBeenCalledTimes(1))

    focusManager.setFocused(false)
    focusManager.setFocused(true)
    await Promise.resolve()
    expect(queryFn).toHaveBeenCalledTimes(1)

    await qc.invalidateQueries()
    await vi.waitFor(() => expect(queryFn).toHaveBeenCalledTimes(2))
    unsub()
  })
})
