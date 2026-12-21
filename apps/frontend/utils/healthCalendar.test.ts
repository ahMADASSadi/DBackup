import { describe, expect, it } from 'vitest'
import { buildHealthCalendar, cellTone } from './healthCalendar'

describe('buildHealthCalendar', () => {
  it('places a failed day on the matching cell', () => {
    const weeks = buildHealthCalendar('2026-12-21', [{ date: '2026-12-21', ok: 1, failed: 2 }], 2)
    const cells = weeks.flatMap(week => week.days)
    const today = cells.find(cell => cell.date === '2026-12-21')
    expect(today).toMatchObject({ ok: 1, failed: 2, inRange: true })
    expect(cellTone(today!)).toBe('mixed')
    expect(cellTone({ date: '2026-12-20', ok: 3, failed: 0, inRange: true })).toBe('ok')
    expect(cellTone({ date: '2026-12-19', ok: 0, failed: 1, inRange: true })).toBe('fail')
  })
})
