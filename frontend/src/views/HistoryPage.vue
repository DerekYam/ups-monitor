<template>
  <div class="history-page">
    <div class="toolbar">
      <div class="time-range">
        <span class="label">Time Range</span>
        <div class="btn-group">
          <button
            v-for="r in ranges"
            :key="r.value"
            :class="['btn', { active: rangeHours === r.value }]"
            @click="setRange(r.value)"
          >{{ r.label }}</button>
        </div>
      </div>
      <span class="live-badge">{{ liveLabel }}</span>
    </div>

    <div class="chart-card">
      <div class="chart-header">
        <h3 class="chart-title">History Chart</h3>
        <div class="param-tabs">
          <button
            v-for="g in groups"
            :key="g.key"
            :class="['tab', { active: activeGroup === g.key }]"
            @click="setGroup(g.key)"
          >{{ g.label }}</button>
        </div>
      </div>
      <div class="param-toggles">
        <label
          v-for="p in groupParams"
          :key="p.key"
          class="toggle"
        >
          <input type="checkbox" :checked="visible[p.key]" @change="toggle(p.key)" />
          <span class="swatch" :style="{ background: p.color }"></span>
          {{ p.label }}
        </label>
      </div>
      <div class="chart-wrapper">
        <canvas ref="chartCanvas"></canvas>
      </div>
      <div v-if="!loading && snapshots.length === 0" class="empty">
        No data recorded yet. Connect to a UPS and wait for samples.
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, nextTick, watch, computed } from 'vue'
import { Chart, registerables } from 'chart.js'
import type { UPSStatus } from '../types/ups'

Chart.register(...registerables)

const ranges = [
  { label: '1h',  value: 1 },
  { label: '6h',  value: 6 },
  { label: '24h', value: 24 },
  { label: '7d',  value: 168 },
]

const groups = [
  { key: 'power',   label: 'Power Quality' },
  { key: 'load',    label: 'Load Power' },
  { key: 'battery', label: 'Battery Health' },
]

interface ParamDef {
  key: string
  label: string
  color: string
  yAxis: 'left' | 'right'
  group: string
}

const params: ParamDef[] = [
  { key: 'inputVoltage',    label: 'Input Voltage',     color: '#1565C0', yAxis: 'left',  group: 'power' },
  { key: 'outputVoltage',   label: 'Output Voltage',    color: '#2E7D32', yAxis: 'left',  group: 'power' },
  { key: 'inputFreq',       label: 'Input Frequency',   color: '#6A1B9A', yAxis: 'left',  group: 'power' },
  { key: 'outputPower',     label: 'Output Power',      color: '#D84315', yAxis: 'left',  group: 'load' },
  { key: 'loadPercent',     label: 'Load %',            color: '#00838F', yAxis: 'right', group: 'load' },
  { key: 'batteryVoltage',  label: 'Battery Voltage',   color: '#F9A825', yAxis: 'left',  group: 'battery' },
  { key: 'capacity',        label: 'Capacity %',         color: '#AD1457', yAxis: 'right', group: 'battery' },
  { key: 'temperature',     label: 'Temperature',       color: '#558B2F', yAxis: 'right', group: 'battery' },
]

const defaultGroup = 'power'
const rangeHours = ref(1)
const activeGroup = ref(defaultGroup)
const snapshots = ref<UPSStatus[]>([])
const loading = ref(false)
const visible = ref<Record<string, boolean>>(
  Object.fromEntries(params.map(p => [p.key, p.key !== 'inputFreq']))
)
const chartCanvas = ref<HTMLCanvasElement | null>(null)
const liveLabel = ref('')
let chart: Chart | null = null
let refreshTimer: ReturnType<typeof setInterval> | null = null

const groupParams = computed(() => params.filter(p => p.group === activeGroup.value))

function toggle(key: string) {
  visible.value[key] = !visible.value[key]
  updateChart()
}

function setGroup(key: string) {
  activeGroup.value = key
  updateChart()
}

async function setRange(h: number) {
  rangeHours.value = h
  await fetchData()
}

async function fetchData() {
  loading.value = true
  try {
    const data: UPSStatus[] = await window.go.main.App.GetHistory(rangeHours.value)
    snapshots.value = data || []
    liveLabel.value = snapshots.value.length > 0
      ? `${snapshots.value.length} samples`
      : ''
  } catch (e) {
    console.error('GetHistory error:', e)
    snapshots.value = []
  } finally {
    loading.value = false
  }
  updateChart()
}

function buildChartData() {
  const labels = snapshots.value.map(s => {
    const d = new Date(s.timestamp)
    const mm = String(d.getMinutes()).padStart(2, '0')
    const hh = String(d.getHours()).padStart(2, '0')
    const dd = String(d.getDate()).padStart(2, '0')
    const M = String(d.getMonth() + 1).padStart(2, '0')
    return rangeHours.value <= 6 ? `${hh}:${mm}` : `${M}/${dd} ${hh}:${mm}`
  })

  const datasets: any[] = []

  for (const p of params) {
    if (p.group !== activeGroup.value) continue
    if (!visible.value[p.key]) continue
    const data = snapshots.value.map(s => (s as any)[p.key])
    if (data.every((v: any) => v === null || v === undefined)) continue
    datasets.push({
      label: p.label,
      data,
      borderColor: p.color,
      backgroundColor: p.color + '22',
      borderWidth: 1.5,
      pointRadius: 0,
      tension: 0.2,
      fill: false,
      yAxisID: p.yAxis === 'right' ? 'y-right' : 'y-left',
    })
  }

  return { labels, datasets }
}

function updateChart() {
  if (!chart) return
  const { labels, datasets } = buildChartData()
  chart.data.labels = labels
  chart.data.datasets = datasets
  chart.update('none')
}

function initChart() {
  if (!chartCanvas.value) return
  const ctx = chartCanvas.value.getContext('2d')
  if (!ctx) return

  const { labels, datasets } = buildChartData()

  chart = new Chart(ctx, {
    type: 'line',
    data: { labels, datasets },
    options: {
      responsive: true,
      maintainAspectRatio: false,
      interaction: {
        intersect: false,
        mode: 'index',
      },
      plugins: {
        legend: { display: false },
        tooltip: {
          backgroundColor: '#37474F',
          titleColor: '#fff',
          bodyColor: '#fff',
          cornerRadius: 4,
          padding: 8,
        },
      },
      scales: {
        x: {
          ticks: { maxTicksLimit: 12, font: { size: 11 }, color: '#757575' },
          grid: { color: '#EEEEEE' },
        },
        'y-left': {
          type: 'linear',
          position: 'left',
          ticks: { font: { size: 11 }, color: '#1565C0' },
          grid: { color: '#EEEEEE' },
          beginAtZero: false,
        },
        'y-right': {
          type: 'linear',
          position: 'right',
          ticks: { font: { size: 11 }, color: '#AD1457' },
          grid: { drawOnChartArea: false },
          beginAtZero: true,
        },
      },
    },
  })
}

watch(rangeHours, fetchData)

onMounted(async () => {
  await fetchData()
  await nextTick()
  initChart()
  // Auto-refresh every 5 seconds
  refreshTimer = setInterval(fetchData, 5000)
})

onUnmounted(() => {
  if (refreshTimer) { clearInterval(refreshTimer); refreshTimer = null }
  if (chart) { chart.destroy(); chart = null }
})
</script>

<style scoped>
.history-page { display: flex; flex-direction: column; gap: 12px; }
.toolbar {
  background: #FFF; border-radius: 8px; padding: 12px 16px;
  box-shadow: 0 1px 3px rgba(0,0,0,.08);
  display: flex; align-items: center; gap: 20px;
}
.time-range { display: flex; align-items: center; gap: 8px; }
.label { font-size: 13px; font-weight: 500; color: #757575; }
.btn-group { display: flex; gap: 4px; }
.btn {
  padding: 4px 14px; border: 1px solid #E0E0E0; border-radius: 4px;
  background: #FFF; color: #616161; font-size: 12px; font-weight: 500;
  cursor: pointer; transition: all .15s;
}
.btn:hover { border-color: #1565C0; color: #1565C0; }
.btn.active { background: #1565C0; color: #FFF; border-color: #1565C0; }

.live-badge {
  margin-left: auto; font-size: 11px; color: #9E9E9E; font-weight: 500;
}
.chart-card {
  background: #FFF; border-radius: 8px;
  box-shadow: 0 1px 3px rgba(0,0,0,.08); padding: 16px;
}
.chart-header {
  display: flex; align-items: center; justify-content: space-between;
  flex-wrap: wrap; gap: 12px; margin-bottom: 12px;
}
.chart-title { font-size: 14px; font-weight: 600; color: #424242; margin: 0; }
.param-tabs {
  display: flex; gap: 4px;
}
.tab {
  padding: 4px 12px; border: 1px solid #E0E0E0; border-radius: 4px;
  background: #FFF; color: #616161; font-size: 12px; font-weight: 500;
  cursor: pointer; transition: all .15s;
}
.tab:hover { border-color: #1565C0; color: #1565C0; }
.tab.active { background: #1565C0; color: #FFF; border-color: #1565C0; }
.param-toggles {
  display: flex; flex-wrap: wrap; gap: 6px 14px; margin-bottom: 12px;
}
.toggle {
  display: flex; align-items: center; gap: 4px;
  font-size: 12px; color: #616161; cursor: pointer;
}
.toggle input { display: none; }
.swatch { width: 10px; height: 10px; border-radius: 50%; display: inline-block; }
.toggle input:not(:checked) + .swatch { opacity: .25; }
.chart-wrapper { position: relative; height: 420px; }
.empty { text-align: center; color: #9E9E9E; padding: 40px 0; font-size: 14px; }
</style>
