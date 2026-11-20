import { QueryClient } from '@tanstack/react-query'
import { settingsKeys } from '@/api/settings'
import { projectSettingsKeys } from './useProjectSettings'
import { projectKeys } from './useProjects'
import { userKeys } from './useUsers'
import { templateKeys } from './useDefaultTemplates'
import { tierModelKeys } from './useTierModels'
import { tieringKeys } from './useTiering'
import { auditKeys } from './useAuditLog'
import { consoleChatKeys } from './useConsoleChats'
import { gitKeys } from './useGitCommits'
import { pythonScriptKeys } from './usePythonScripts'
import { ticketKeys } from './useTickets'

export const NON_WS_STALE_TIME = 30_000

// Prefixes no WS event invalidates; they keep a finite staleTime so they still refetch on mount.
const nonWsPrefixes: readonly (readonly unknown[])[] = [
  settingsKeys.all,
  projectSettingsKeys.all,
  projectKeys.all,
  userKeys.all,
  ['system-agents'],
  templateKeys.all,
  tierModelKeys.all,
  tieringKeys.all,
  auditKeys.all,
  consoleChatKeys.list(),
  [...consoleChatKeys.all, 'detail'],
  gitKeys.lists(),
  pythonScriptKeys.all,
  [...ticketKeys.all, 'search'],
]

// WS reducer + onopen invalidateAll own freshness, so no focus/reconnect refetch.
export function createQueryClient(): QueryClient {
  const qc = new QueryClient({
    defaultOptions: {
      queries: {
        staleTime: Infinity,
        refetchOnWindowFocus: false,
        refetchOnReconnect: false,
      },
    },
  })
  for (const prefix of nonWsPrefixes) {
    qc.setQueryDefaults(prefix, { staleTime: NON_WS_STALE_TIME })
  }
  return qc
}
