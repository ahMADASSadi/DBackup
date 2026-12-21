<template>
  <section>
    <header class="mb-6 flex flex-wrap items-start justify-between gap-3">
      <div>
        <h1 class="text-xl font-semibold">Health checks</h1>
        <p class="text-sm text-zinc-500">Source connectivity, newest first. Green is reachable. Red is a failed check.</p>
      </div>
      <button type="button" class="rounded-md bg-emerald-700 px-3 py-2 text-sm text-white" :disabled="running" @click="runNow">{{ running ? 'Checking…' : 'Run checks' }}</button>
    </header>
    <form class="mb-4 grid gap-3 md:grid-cols-3" @submit.prevent="load">
      <label class="text-sm">Source
        <select v-model="filters.source_id" class="field">
          <option value="">All</option>
          <option v-for="source in sources" :key="source.id" :value="source.id">{{ source.name }}</option>
        </select>
      </label>
      <label class="text-sm">Status
        <select v-model="filters.status" class="field">
          <option value="">All</option>
          <option value="ok">ok</option>
          <option value="failed">failed</option>
        </select>
      </label>
      <button type="submit" class="rounded-md border border-zinc-300 px-3 py-2 text-sm dark:border-zinc-700 md:mt-6 md:w-fit">Apply filters</button>
    </form>
    <div ref="calendarBox" class="mb-6 overflow-x-auto rounded-lg border border-zinc-200 bg-white p-4 dark:border-zinc-800 dark:bg-zinc-900">
      <div class="mb-3 flex flex-wrap items-center justify-between gap-2 text-xs text-zinc-500">
        <p>Last year, one square per day.</p>
        <p class="flex items-center gap-2">
          <span class="inline-flex items-center gap-1"><i class="cal-swatch" :style="{ background: toneColor('none') }"></i>None</span>
          <span class="inline-flex items-center gap-1"><i class="cal-swatch" :style="{ background: toneColor('ok') }"></i>OK</span>
          <span class="inline-flex items-center gap-1"><i class="cal-swatch" :style="{ background: toneColor('mixed') }"></i>Mixed</span>
          <span class="inline-flex items-center gap-1"><i class="cal-swatch" :style="{ background: toneColor('fail') }"></i>Failed</span>
        </p>
      </div>
      <div class="inline-grid gap-[3px]" :style="{ gridTemplateColumns: `1.6rem repeat(${weeks.length}, 10px)` }">
        <span></span>
        <span v-for="(week, index) in weeks" :key="`m-${index}`" class="h-4 overflow-visible text-[10px] leading-4 text-zinc-500">{{ week.month }}</span>
        <template v-for="row in 7" :key="`r-${row}`">
          <span class="pr-1 text-right text-[10px] leading-[10px] text-zinc-500">{{ rowLabel(row - 1) }}</span>
          <button
            v-for="(week, index) in weeks"
            :key="`${index}-${row}`"
            type="button"
            class="cal-cell"
            :style="{ background: toneColor(cellTone(week.days[row - 1])) }"
            :title="cellTitle(week.days[row - 1])"
            :disabled="!week.days[row - 1].inRange"
          />
        </template>
      </div>
    </div>
    <p v-if="error" class="mb-4 rounded-md bg-red-50 px-3 py-2 text-sm text-red-800 dark:bg-red-950 dark:text-red-200" role="alert">{{ error }}</p>
    <p v-if="pending" class="text-sm text-zinc-500">Loading…</p>
    <EmptyState v-else-if="!page.items.length" message="No health checks yet." />
    <div v-else class="overflow-hidden rounded-lg border border-zinc-200 bg-white dark:border-zinc-800 dark:bg-zinc-900">
      <table class="w-full text-left text-sm">
        <thead class="text-xs uppercase text-zinc-500">
          <tr>
            <th class="w-10 px-3 py-2"></th>
            <th class="px-3 py-2">Check</th>
            <th class="px-3 py-2">Source</th>
            <th class="px-3 py-2">When</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="item in page.items" :key="item.id" class="border-t border-zinc-200 align-top dark:border-zinc-800">
            <td class="px-3 py-3">
              <span class="inline-flex h-5 w-5 items-center justify-center rounded-full text-xs font-bold text-white" :class="item.status === 'ok' ? 'bg-emerald-600' : 'bg-red-600'" :aria-label="item.status === 'ok' ? 'Successful check' : 'Failed check'">{{ item.status === 'ok' ? '✓' : '✕' }}</span>
            </td>
            <td class="px-3 py-3">
              <p class="font-medium" :class="item.status === 'ok' ? 'text-emerald-800 dark:text-emerald-300' : 'text-red-800 dark:text-red-300'">{{ item.status === 'ok' ? 'Connection succeeded' : (item.error_summary || 'Connection failed') }}</p>
              <p class="mt-1 font-mono text-xs text-zinc-500">{{ item.id.slice(0, 8) }} · {{ item.trigger }} · {{ item.latency_ms }} ms</p>
            </td>
            <td class="px-3 py-3">{{ item.source_name }}</td>
            <td class="px-3 py-3 text-zinc-500">{{ formatTime(item.checked_at) }}</td>
          </tr>
        </tbody>
      </table>
    </div>
    <div v-if="page.total > page.limit" class="mt-4 flex gap-2 text-sm">
      <button type="button" class="rounded border border-zinc-300 px-2 py-1 dark:border-zinc-700" :disabled="page.offset === 0" @click="shift(-page.limit)">Previous</button>
      <button type="button" class="rounded border border-zinc-300 px-2 py-1 dark:border-zinc-700" :disabled="page.offset + page.limit >= page.total" @click="shift(page.limit)">Next</button>
    </div>
  </section>
</template>

<script setup lang="ts">
import type { HealthCheckPage, HealthCheckSummary, Source } from '~/types/api'
import { formatTime } from '~/utils/format'
import { buildHealthCalendar, cellTone, type CalendarCell } from '~/utils/healthCalendar'

const api = useApi()
const theme = useTheme()
const calendarBox = ref<HTMLElement | null>(null)
const sources = ref<Source[]>([])
const page = ref<HealthCheckPage>({ items: [], total: 0, limit: 50, offset: 0 })
const summary = ref<HealthCheckSummary>({ from: '', to: '', days: [] })
const filters = reactive({ source_id: '', status: '' })
const pending = ref(true)
const running = ref(false)
const error = ref('')
let timer: ReturnType<typeof setInterval> | undefined

const weeks = computed(() => buildHealthCalendar(summary.value.to || new Date().toISOString().slice(0, 10), summary.value.days))

function query() {
  const params = new URLSearchParams()
  if (filters.source_id) params.set('source_id', filters.source_id)
  if (filters.status) params.set('status', filters.status)
  params.set('limit', String(page.value.limit))
  params.set('offset', String(page.value.offset))
  return `/healthchecks?${params.toString()}`
}

function summaryQuery() {
  const params = new URLSearchParams()
  if (filters.source_id) params.set('source_id', filters.source_id)
  const suffix = params.toString()
  return suffix ? `/healthchecks/summary?${suffix}` : '/healthchecks/summary'
}

async function load() {
  try {
    const [nextPage, nextSummary] = await Promise.all([
      api.get<HealthCheckPage>(query()),
      api.get<HealthCheckSummary>(summaryQuery()),
    ])
    page.value = nextPage
    summary.value = nextSummary
    error.value = ''
    await nextTick()
    if (calendarBox.value) calendarBox.value.scrollLeft = calendarBox.value.scrollWidth
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Could not load health checks'
  } finally {
    pending.value = false
  }
}

function shift(delta: number) {
  page.value.offset = Math.max(0, page.value.offset + delta)
  load()
}

async function runNow() {
  running.value = true
  try {
    await api.post('/healthchecks/run', {})
    page.value.offset = 0
    await load()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Health check failed'
  } finally {
    running.value = false
  }
}

function rowLabel(day: number) {
  return day === 1 ? 'Mon' : day === 3 ? 'Wed' : day === 5 ? 'Fri' : ''
}

function cellTitle(cell: CalendarCell) {
  if (!cell.inRange) return ''
  if (!cell.ok && !cell.failed) return `${cell.date}: no checks`
  return `${cell.date}: ${cell.ok} ok, ${cell.failed} failed`
}

function toneColor(tone: string) {
  if (tone === 'ok') return '#216e39'
  if (tone === 'mixed') return '#9e6a03'
  if (tone === 'fail') return '#da3633'
  if (tone === 'empty') return 'transparent'
  return theme.theme.value === 'dark' ? '#161b22' : '#d4d4d8'
}

onMounted(async () => {
  try {
    const body = await api.get<{ items: Source[] }>('/sources')
    sources.value = body.items
  } catch { sources.value = [] }
  await load()
  timer = setInterval(load, 15000)
})
onBeforeUnmount(() => { if (timer) clearInterval(timer) })
</script>

<style scoped>
.field { @apply mt-1 w-full rounded-md border border-zinc-300 bg-white px-3 py-2 dark:border-zinc-700 dark:bg-zinc-950; }
.cal-cell, .cal-swatch { @apply inline-block h-[10px] w-[10px] rounded-[2px] border-0 p-0; }
.cal-cell:disabled { @apply opacity-0; }
</style>
