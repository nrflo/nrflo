import type { MessageWithTime } from '@/types/workflow'

// Mirrors the spawner's `exit=%d (%s)` validation result line.
const EXIT_LINE = /^exit=(-?\d+)\b/

export function exitLineFailed(content: string): boolean {
  const m = EXIT_LINE.exec(content)
  return m !== null && Number(m[1]) !== 0
}

// Pairs each validation `$ cmd` row with the `exit=` row that follows it.
// Unpaired `$` rows (still running) are absent from the map.
export function pairValidationFailures(messages: MessageWithTime[]): Map<number, boolean> {
  const result = new Map<number, boolean>()
  let pending: number | null = null
  for (let i = 0; i < messages.length; i++) {
    const msg = messages[i]
    if (msg.category !== 'validation') continue
    if (msg.content.startsWith('$ ')) {
      pending = i
    } else if (pending !== null && EXIT_LINE.test(msg.content)) {
      result.set(pending, exitLineFailed(msg.content))
      pending = null
    }
  }
  return result
}
