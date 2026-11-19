import { describe, it, expect, vi } from 'vitest'
import { render, screen } from '@testing-library/react'
import { MessageTable } from './MessageTable'
import type { MessageWithTime } from '@/types/workflow'

const m = (content: string): MessageWithTime => ({
  content,
  category: 'validation',
  created_at: '2026-01-01T00:00:00Z',
})

function table(messages: MessageWithTime[]) {
  return (
    <MessageTable
      filteredMessages={messages}
      categoryFilter="all"
      setCategoryFilter={vi.fn()}
      categoryCounts={{}}
      normalizedCount={messages.length}
    />
  )
}

function rowClass(text: string): string {
  const row = screen.getAllByTestId('message-row').find((r) => r.textContent?.includes(text))
  if (!row) throw new Error(`no row containing ${text}`)
  return row.className
}

describe('MessageTable validation status', () => {
  it('colors paired validation rows by exit status and reacts to a late exit row', () => {
    const base = [m('$ a'), m('exit=0 (1s)'), m('$ b'), m('exit=1 (1s)'), m('$ c')]
    const { rerender } = render(table(base))

    expect(rowClass('$ a')).toContain('border-l-emerald-500')
    expect(rowClass('exit=0')).toContain('border-l-emerald-500')
    expect(rowClass('$ b')).toContain('border-l-destructive')
    expect(rowClass('exit=1')).toContain('border-l-destructive')
    expect(rowClass('$ c')).toContain('border-l-emerald-500')

    rerender(table([...base, m('exit=3 (1s)')]))
    expect(rowClass('$ c')).toContain('border-l-destructive')
  })
})
