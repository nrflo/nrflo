import { describe, it, expect } from 'vitest'
import { exitLineFailed, pairValidationFailures } from './validationStatus'
import type { MessageWithTime } from '@/types/workflow'

const m = (content: string, category: MessageWithTime['category'] = 'validation'): MessageWithTime => ({
  content,
  category,
  created_at: '2026-01-01T00:00:00Z',
})

describe('exitLineFailed', () => {
  it.each([
    ['exit=0 (1s)', false],
    ['exit=1 (1s)', true],
    ['exit=-1 (5m0s)', true],
    ['$ exit=1', false],
    ['exit=abc', false],
  ])('%s -> %s', (content, expected) => {
    expect(exitLineFailed(content)).toBe(expected)
  })
})

describe('pairValidationFailures', () => {
  it('pairs each $ row with the following exit row', () => {
    const r = pairValidationFailures([m('$ a'), m('exit=0 (1s)'), m('$ b'), m('exit=1 (1s)')])
    expect([...r.entries()]).toEqual([[0, false], [2, true]])
  })

  it('omits a trailing unpaired $ row', () => {
    const r = pairValidationFailures([m('$ a'), m('exit=0 (1s)'), m('$ c')])
    expect(r.has(2)).toBe(false)
    expect(r.size).toBe(1)
  })

  it('pairs across interleaved non-validation messages', () => {
    const r = pairValidationFailures([m('$ a'), m('thinking...', 'text'), m('exit=1 (1s)')])
    expect(r.get(0)).toBe(true)
  })

  it('maps only the latest $ when two precede one exit', () => {
    const r = pairValidationFailures([m('$ a'), m('$ b'), m('exit=1 (1s)')])
    expect([...r.entries()]).toEqual([[1, true]])
  })
})
