<script setup lang="ts">
import { ArrowUpRight, CircleAlert, Database, LockKeyhole, RefreshCw, Sparkles } from '@lucide/vue'

type Row = { value?: string; count?: number; field?: string; observed_or_inferred?: number; unavailable?: number }
type ApiResponse = { data?: Record<string, unknown> | Row[]; meta?: Record<string, unknown> }
type ChartInstance = { dispose: () => void; resize: () => void }
type ChartKind = 'bar' | 'doughnut'

const mode = ref<'demo' | 'live'>('demo')
const loading = ref(true)
const error = ref('')
const overview = ref<ApiResponse | null>(null)
const regions = ref<ApiResponse | null>(null)
const sectors = ref<ApiResponse | null>(null)
const occupations = ref<ApiResponse | null>(null)
const skills = ref<ApiResponse | null>(null)
const quality = ref<ApiResponse | null>(null)
const weekly = ref<ApiResponse | null>(null)
const chartRefs = { sectors: ref<HTMLElement | null>(null), occupations: ref<HTMLElement | null>(null), skills: ref<HTMLElement | null>(null), regions: ref<HTMLElement | null>(null) }
let charts: ChartInstance[] = []

const api = useSandboxApi({ proxy: true })
const rows = (response: ApiResponse | null) => Array.isArray(response?.data) ? response.data as Row[] : []
const meta = computed(() => overview.value?.meta ?? sectors.value?.meta ?? {})
const counts = computed(() => {
  const value = overview.value?.data as Record<string, number> | undefined
  if (!value) return value
  return { ...value, valid: value.valid ?? value.active_postings, input_records: value.input_records ?? value.sample_size }
})
const sampleSize = computed(() => meta.value.sample_size ?? counts.value?.valid ?? null)
const freshness = computed(() => meta.value.snapshot ? `Snapshot ${String(meta.value.snapshot).slice(0, 12)}` : 'Snapshot unavailable')
function retryMessage(response: Response) {
  const retryAfter = response.headers.get('retry-after')
  if (!retryAfter) return 'The sandbox is temporarily rate limited.'
  const seconds = Number(retryAfter)
  if (!Number.isFinite(seconds)) return `The sandbox is rate limited until ${retryAfter}.`
  const retryAt = new Date(Date.now() + seconds * 1000)
  return `The sandbox is rate limited. Retry after ${retryAt.toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}.`
}

async function loadDemo() {
  loading.value = true; error.value = ''
  try {
    const endpointKeys = ['overview', 'regions', 'sectors', 'occupations', 'skills', 'data-quality'] as const
    const requests = await Promise.all(endpointKeys.map(async key => {
      const response = await api.read(key, '', 1, 100)
      if (!response.ok) throw new Error(response.status === 429 ? retryMessage(response) : `Sandbox request failed for ${key}.`)
      return [key, await response.json() as ApiResponse] as const
    }))
    const result = Object.fromEntries(requests)
    const emptyResponse = (): ApiResponse => ({ data: [], meta: {} })
    overview.value = result.overview ?? emptyResponse()
    regions.value = result.regions ?? emptyResponse()
    sectors.value = result.sectors ?? emptyResponse()
    occupations.value = result.occupations ?? emptyResponse()
    skills.value = result.skills ?? emptyResponse()
    quality.value = result['data-quality'] ?? emptyResponse()
    await nextTick(); renderCharts()
  } catch (cause) { error.value = cause instanceof Error ? cause.message : 'The sandbox could not be reached.' } finally { loading.value = false }
}

async function loadLive() {
  loading.value = true; error.value = ''
  try {
    const endpointKeys = ['overview', 'regions', 'sectors', 'occupations', 'skills'] as const
    const requests = await Promise.all(endpointKeys.map(async key => { const response = await api.liveRead(key, key === 'overview' ? undefined : 1, key === 'overview' ? undefined : 50); if (!response.ok) throw new Error(`Live analytics unavailable (${response.status}).`); return [key, await response.json() as ApiResponse] as const }))
    const weeklyResponse = await api.liveRead('weekly-comparison')
    weekly.value = weeklyResponse.ok ? await weeklyResponse.json() as ApiResponse : null
    const result = Object.fromEntries(requests); overview.value = result.overview ?? null; regions.value = result.regions ?? null; sectors.value = result.sectors ?? null; occupations.value = result.occupations ?? null; skills.value = result.skills ?? null; await nextTick(); renderCharts()
  } catch (cause) { error.value = cause instanceof Error ? cause.message : 'Live analytics unavailable.' } finally { loading.value = false }
}

function renderCharts() {
  if (!import.meta.client) return
  import('echarts').then(({ init }) => {
    charts.forEach(chart => chart.dispose()); charts = []
    const palette = ['#5b50b5', '#d4815f', '#2d8b78', '#b28b32', '#6a7fb4', '#bb5d78']
    const create = (element: HTMLElement | null, response: ApiResponse | null, kind: ChartKind) => {
      if (!element) return
      const chart = init(element); const items = rows(response).slice(0, 8)
      chart.setOption({ animationDuration: 400, color: palette, tooltip: { trigger: kind === 'bar' ? 'axis' : 'item' }, grid: { left: 8, right: 18, top: 8, bottom: 8, containLabel: true }, xAxis: kind === 'bar' ? { type: 'value', splitLine: { lineStyle: { color: '#dedfe8' } } } : undefined, yAxis: kind === 'bar' ? { type: 'category', data: items.map(item => item.value), axisLabel: { color: '#777' } } : undefined, series: [{ type: kind === 'bar' ? 'bar' : 'pie', data: kind === 'bar' ? items.map(item => item.count) : items.map(item => ({ name: item.value, value: item.count })), radius: kind === 'doughnut' ? ['48%', '74%'] : undefined, label: kind === 'doughnut' ? { color: '#777' } : undefined, itemStyle: { borderRadius: kind === 'bar' ? 3 : 0 } }] })
      charts.push(chart)
    }
    create(chartRefs.sectors.value, sectors.value, 'doughnut'); create(chartRefs.occupations.value, occupations.value, 'bar'); create(chartRefs.skills.value, skills.value, 'bar'); create(chartRefs.regions.value, regions.value, 'bar')
  })
}

function resizeCharts() { charts.forEach(chart => chart.resize()) }

function setMode(next: 'demo' | 'live') { mode.value = next; if (next === 'demo') loadDemo(); else loadLive() }
onMounted(() => { window.addEventListener('resize', resizeCharts); loadDemo() })
onBeforeUnmount(() => { window.removeEventListener('resize', resizeCharts); charts.forEach(chart => chart.dispose()) })
useSeoMeta({ title: 'Market insights', description: 'Explore Talvex synthetic Moroccan labor market intelligence.' })
</script>

<template>
  <div class="market-page wrap">
    <header class="market-hero">
      <div>
        <p class="eyeline">TALVEX / MARKET SIGNALS</p>
        <h1>See the shape of demand.</h1>
        <p class="market-lede">A privacy-safe view of the attributes Talvex can turn into market intelligence. Explore the synthetic sandbox, then build with the same aggregate endpoints.</p>
        <div class="market-actions">
          <Button :variant="mode === 'demo' ? 'default' : 'outline'" @click="setMode('demo')"><Sparkles :size="15" /> Demo mode</Button>
          <Button :variant="mode === 'live' ? 'default' : 'outline'" @click="setMode('live')"><Database :size="15" /> Live mode</Button>
          <NuxtLink class="market-doc-link" to="/docs/endpoints">Explore the API <ArrowUpRight :size="14" /></NuxtLink>
        </div>
      </div>
      <aside class="market-brief panel">
        <div class="market-brief-top"><span class="signal-dot" /> {{ mode === 'demo' ? 'Synthetic sandbox' : 'Live intelligence' }}</div>
        <strong>{{ mode === 'demo' ? '12' : '—' }}</strong>
        <span>{{ mode === 'demo' ? 'registered fixture sources' : 'live sources available' }}</span>
        <p>{{ mode === 'demo' ? 'Aggregates only. Small groups are suppressed.' : 'Wadifa Info · CC BY 4.0 · Public-sector recruitment notices.' }}</p>
      </aside>
    </header>

    <div v-if="error" class="market-unavailable panel"><CircleAlert :size="20" /><div><strong>{{ mode === 'demo' ? 'Sandbox unavailable' : 'Live analytics unavailable' }}</strong><p>{{ error }}</p><Button size="sm" variant="outline" @click="mode === 'demo' ? loadDemo() : loadLive()">Retry</Button></div></div>
    <template v-else>
      <section class="market-kpis" aria-label="Market overview">
        <div class="metric panel"><span>Valid postings</span><strong v-if="!loading">{{ counts?.valid ?? '—' }}</strong><Skeleton v-else class="metric-skeleton" /><small>After privacy validation</small></div>
        <div class="metric panel"><span>Input records</span><strong v-if="!loading">{{ counts?.input_records ?? '—' }}</strong><Skeleton v-else class="metric-skeleton" /><small>Before quarantine</small></div>
        <div class="metric panel"><span>Sample coverage</span><strong v-if="!loading">{{ sampleSize ?? '—' }}</strong><Skeleton v-else class="metric-skeleton" /><small>Current denominator</small></div>
        <div class="metric panel"><span>Dataset signal</span><strong v-if="!loading" class="metric-signal">{{ freshness }}</strong><Skeleton v-else class="metric-skeleton" /><small>Fixture snapshot</small></div>
      </section>

      <section class="market-section market-section-intro"><div><p class="eyeline">WHAT THE SAMPLE SAYS</p><h2>Demand clusters by place, craft, and capability.</h2></div><p class="muted">{{ mode === 'demo' ? 'Counts are aggregated from synthetic postings.' : 'Counts are aggregated from Wadifa Info public-sector recruitment notices.' }} Suppressed groups and missing values stay visible in the data-quality notes.</p></section>
      <section class="market-grid market-grid-wide">
        <article class="panel chart-panel chart-panel-wide"><header class="panel-head"><div><h3>Occupations in demand</h3><p class="chart-note">Top observed occupational groups</p></div><span class="chart-meta">Top 8</span></header><Skeleton v-if="loading" class="chart-skeleton" /><div v-else :ref="chartRefs.occupations" class="echart" aria-label="Occupations bar chart" /></article>
        <article class="panel chart-panel"><header class="panel-head"><div><h3>Sector mix</h3><p class="chart-note">Observed sector groups</p></div></header><Skeleton v-if="loading" class="chart-skeleton" /><div v-else :ref="chartRefs.sectors" class="echart echart-doughnut" aria-label="Sector distribution chart" /></article>
      </section>
      <section class="market-grid">
        <article class="panel chart-panel"><header class="panel-head"><div><h3>Skills requested</h3><p class="chart-note">A posting may count across skills</p></div></header><Skeleton v-if="loading" class="chart-skeleton" /><div v-else :ref="chartRefs.skills" class="echart" aria-label="Skills bar chart" /></article>
        <article class="panel chart-panel"><header class="panel-head"><div><h3>Geographic spread</h3><p class="chart-note">Morocco region coverage</p></div></header><Skeleton v-if="loading" class="chart-skeleton" /><div v-else :ref="chartRefs.regions" class="echart" aria-label="Regional distribution chart" /></article>
      </section>

      <section v-if="mode === 'live' && weekly?.data" class="market-section weekly-section"><div><p class="eyeline">WEEKLY PULSE</p><h2>Current week against the prior week.</h2><p class="muted">Compared using the same elapsed days in Africa/Casablanca. Unknown publication dates and confirmed duplicates are excluded.</p></div><div class="weekly-metrics"><div class="metric panel"><span>Previous week</span><strong>{{ (weekly.data as any).previous_week?.count ?? '—' }}</strong></div><div class="metric panel"><span>Current week</span><strong>{{ (weekly.data as any).current_week?.count ?? '—' }}</strong></div><div class="metric panel"><span>Change</span><strong>{{ (weekly.data as any).change_percent == null ? '—' : `${(weekly.data as any).change_percent}%` }}</strong></div></div></section>
      <section class="market-grid market-grid-lower">
        <article class="panel insight-panel"><header class="panel-head"><div><h3>Demand over time</h3><p class="chart-note">Publication dates are not available in this snapshot</p></div></header><div class="empty-insight"><RefreshCw :size="18" /><span>Awaiting a date-complete dataset</span></div></article>
        <article class="panel insight-panel"><header class="panel-head"><div><h3>Salary insights</h3><p class="chart-note">Shown only with sufficient observations</p></div></header><div class="empty-insight"><LockKeyhole :size="18" /><span>Suppressed until the sample supports safe reporting</span></div></article>
      </section>
      <section class="market-section coverage-section"><div><p class="eyeline">COVERAGE & QUALITY</p><h2>Know what the signal can support.</h2><p class="muted">Freshness, field completeness, and source coverage travel with every response.</p></div><div class="quality-list"><div><span>Environment</span><strong>{{ meta.environment ?? '—' }}</strong></div><div><span>Classification</span><strong>{{ meta.data_classification ?? '—' }}</strong></div><div><span>Privacy floor</span><strong>Minimum group {{ meta.min_group_size ?? '—' }}</strong></div><div><span>Sources represented</span><strong>{{ meta.fixture_sources ?? 'Synthetic snapshot' }}</strong></div></div></section>
      <footer class="market-convert panel"><div><p class="eyeline">TAKE THE SIGNAL WITH YOU</p><h2>Build on the same aggregate contract.</h2><p class="muted">Read the endpoint guide or generate a sandbox key for your own integration test.</p></div><div class="market-actions"><Button as-child><NuxtLink to="/api-key">Get a sandbox key</NuxtLink></Button><Button as-child variant="outline"><NuxtLink to="/docs/endpoints">View endpoints</NuxtLink></Button></div></footer>
    </template>
  </div>
</template>

<style scoped>
.market-page { padding-block: 52px 72px; }
.market-hero { display:grid; grid-template-columns:minmax(0,1fr) 260px; gap:36px; align-items:end; padding-bottom:42px; border-bottom:1px solid var(--hair); }
.market-hero h1 { max-width:10ch; }
.market-lede { max-width:61ch; color:var(--dim); font-size:1.02rem; margin-top:16px; }
.market-actions { display:flex; align-items:center; flex-wrap:wrap; gap:9px; margin-top:21px; }
.market-actions button { display:inline-flex; align-items:center; gap:7px; }
.market-doc-link { display:inline-flex; align-items:center; gap:4px; color:var(--brand-ink); font-size:.86rem; margin-left:5px; }
.market-brief { padding:19px; display:grid; gap:3px; border-top:3px solid var(--brand); }
.market-brief-top { display:flex; align-items:center; gap:7px; color:var(--dim); font: .72rem var(--font-geist-mono); }
.signal-dot { width:7px; height:7px; border-radius:50%; background:var(--good); }
.market-brief strong { font-size:2.4rem; letter-spacing:-.08em; margin-top:7px; }
.market-brief span:not(.signal-dot),.market-brief p { color:var(--dim); font-size:.8rem; }
.market-brief p { border-top:1px solid var(--hair); margin-top:13px; padding-top:11px; }
.market-unavailable { display:flex; gap:12px; padding:17px; margin-top:24px; color:var(--bad); }
.market-unavailable p { color:var(--dim); margin-top:4px; }
.market-unavailable button { margin-top:10px; }
.market-kpis { display:grid; grid-template-columns:repeat(4,minmax(0,1fr)); gap:12px; padding-block:24px; }
.metric { padding:16px; display:grid; gap:4px; }
.metric span,.metric small { color:var(--dim); font-size:.78rem; }
.metric strong { font-size:1.6rem; letter-spacing:-.05em; min-height:32px; }
.metric-signal { font: .82rem var(--font-geist-mono); letter-spacing:-.02em !important; padding-top:7px; }
.metric small { font-size:.72rem; }
.metric-skeleton { height:31px; width:70%; }
.market-section { border-top:1px solid var(--hair); padding-block:38px; display:grid; grid-template-columns:1.1fr 1fr; gap:30px; align-items:end; }
.market-section h2 { max-width:18ch; margin-top:8px; }
.market-section-intro > p { max-width:42ch; justify-self:end; }
.market-grid { display:grid; grid-template-columns:repeat(2,minmax(0,1fr)); gap:14px; margin-bottom:14px; }
.market-grid-wide { grid-template-columns:1.35fr .65fr; }
.chart-panel { min-width:0; overflow:hidden; }
.chart-panel .panel-head { align-items:flex-start; }
.chart-note { color:var(--dim); font-size:.76rem; margin-top:4px; }
.chart-meta { color:var(--dim); font: .7rem var(--font-geist-mono); }
.echart { height:300px; width:100%; padding:4px 10px 10px; }
.echart-doughnut { height:300px; }
.chart-skeleton { height:300px; margin:15px; }
.market-grid-lower { margin-top:14px; }
.weekly-section { align-items:stretch; }
.weekly-metrics { display:grid; grid-template-columns:repeat(3,minmax(0,1fr)); gap:10px; }
.insight-panel { min-height:214px; }
.empty-insight { min-height:140px; display:flex; align-items:center; justify-content:center; gap:8px; color:var(--dim); font-size:.82rem; padding:20px; text-align:center; }
.coverage-section { align-items:start; }
.coverage-section h2 { max-width:15ch; }
.quality-list { border-top:1px solid var(--hair); }
.quality-list div { display:flex; justify-content:space-between; gap:15px; padding:11px 0; border-bottom:1px solid var(--hair); font-size:.82rem; }
.quality-list span { color:var(--dim); }
.quality-list strong { font-weight:550; text-align:right; }
.market-convert { padding:24px; display:flex; justify-content:space-between; gap:20px; align-items:end; margin-top:15px; }
.market-convert h2 { margin-top:6px; font-size:1.5rem; }
@media (max-width:800px) { .market-hero { grid-template-columns:1fr; gap:23px; } .market-brief { max-width:330px; } .market-kpis { grid-template-columns:repeat(2,minmax(0,1fr)); } .market-section,.coverage-section { grid-template-columns:1fr; gap:18px; } .market-section-intro > p { justify-self:start; } .market-convert { align-items:flex-start; flex-direction:column; } }
@media (max-width:560px) { .market-page { padding-block:29px 48px; } .market-kpis,.market-grid,.market-grid-wide { grid-template-columns:1fr; } .market-hero h1 { font-size:clamp(2.45rem,13vw,3.5rem); } .echart,.echart-doughnut { height:260px; } .metric-signal { font-size:.76rem; } }
</style>
