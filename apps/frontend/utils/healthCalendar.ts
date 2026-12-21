import type { HealthCheckDay } from '~/types/api'

export type CalendarCell = {
  date: string
  ok: number
  failed: number
  inRange: boolean
}

export type CalendarWeek = {
  days: CalendarCell[]
  month: string
}

const monthNames = ['Jan', 'Feb', 'Mar', 'Apr', 'May', 'Jun', 'Jul', 'Aug', 'Sep', 'Oct', 'Nov', 'Dec']

function utcDate(value: string): Date {
  return new Date(`${value}T00:00:00.000Z`)
}

function isoDay(date: Date): string {
  return date.toISOString().slice(0, 10)
}

export function buildHealthCalendar(to: string, days: HealthCheckDay[], weeks = 53): CalendarWeek[] {
  const end = utcDate(to)
  const windowStart = new Date(end)
  windowStart.setUTCDate(end.getUTCDate() - (weeks * 7 - 1))
  const start = new Date(windowStart)
  start.setUTCDate(start.getUTCDate() - start.getUTCDay())
  const byDate = new Map(days.map(day => [day.date, day]))
  const out: CalendarWeek[] = []
  const cursor = new Date(start)
  while (cursor <= end) {
    const week: CalendarWeek = { days: [], month: '' }
    for (let i = 0; i < 7; i++) {
      const date = isoDay(cursor)
      const hit = byDate.get(date)
      week.days.push({
        date,
        ok: hit?.ok || 0,
        failed: hit?.failed || 0,
        inRange: cursor >= windowStart && cursor <= end,
      })
      if (cursor.getUTCDate() === 1) week.month = monthNames[cursor.getUTCMonth()]
      cursor.setUTCDate(cursor.getUTCDate() + 1)
    }
    if (!week.month && out.length === 0) week.month = monthNames[utcDate(week.days[0].date).getUTCMonth()]
    out.push(week)
  }
  return out
}

export function cellTone(cell: CalendarCell): 'empty' | 'none' | 'ok' | 'fail' | 'mixed' {
  if (!cell.inRange) return 'empty'
  if (cell.failed > 0 && cell.ok === 0) return 'fail'
  if (cell.failed > 0) return 'mixed'
  if (cell.ok > 0) return 'ok'
  return 'none'
}
