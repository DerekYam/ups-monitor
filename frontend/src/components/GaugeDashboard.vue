<template>
  <div class="gauge-dashboard">
    <h3>Real-Time Metrics</h3>
    <div class="gauges-grid">
      <div class="gauge-card" v-for="g in gauges" :key="g.label">
        <div class="gauge-label">{{ g.label }}</div>
        <div class="gauge-value" :style="{ color: g.color }">{{ g.value }}</div>
        <div class="gauge-unit">{{ g.unit }}</div>
        <!-- simple bar -->
        <div class="gauge-bar">
          <div class="gauge-fill" :style="{ width: g.percent + '%', background: g.color }"></div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { UPSStatus } from '../types/ups'

const props = defineProps<{ status: UPSStatus | null }>()

const gauges = computed(() => {
  const s = props.status
  if (!s) return []
  return [
    makeGauge('Input Voltage', s.inputVoltage, 'V', 0, 300, s.inputVoltage < 200 || s.inputVoltage > 260),
    makeGauge('Output Voltage', s.outputVoltage, 'V', 0, 300, s.outputVoltage < 200 || s.outputVoltage > 260),
    makeGauge('Input Frequency', s.inputFreq, 'Hz', 45, 65, s.inputFreq < 48 || s.inputFreq > 52),
    makeGauge('Temperature', s.temperature, '°C', 0, 60, s.temperature > 40, undefined, 'N/A'),
    makeGauge('Load %', s.loadPercent, '%', 0, 100, s.loadPercent > 80),
    makeGauge('Battery Capacity', s.capacity, '%', 0, 100, false, s.capacity < 30 ? (s.capacity < 15 ? '#f44336' : '#ff9800') : undefined),
  ]
})

function makeGauge(label: string, value: number, unit: string, min: number, max: number, alert: boolean, alertColor?: string, emptyLabel?: string) {
  const percent = Math.min(100, Math.max(0, ((value - min) / (max - min)) * 100))
  let color = '#4fc3f7'
  if (alertColor) {
    color = alertColor
  } else if (alert) {
    color = '#f44336'
  }
  const displayValue = value != null
    ? (value === 0 && emptyLabel ? emptyLabel : (Number.isInteger(value) ? value.toString() : value.toFixed(1)))
    : '--'
  return {
    label, unit, percent, color,
    value: displayValue,
  }
}
</script>

<style scoped>
.gauge-dashboard { padding: 16px 0; }
.gauge-dashboard h3 { font-size: 13px; color: #667788; margin-bottom: 12px; }
.gauges-grid { display: grid; grid-template-columns: repeat(6, 1fr); gap: 12px; }
.gauge-card {
  padding: 12px; background: #1a2a3a;
  border: 1px solid #2a3a4a; border-radius: 8px;
  text-align: center;
}
.gauge-label { font-size: 10px; color: #667788; text-transform: uppercase; margin-bottom: 4px; }
.gauge-value { font-size: 24px; font-weight: 700; }
.gauge-unit { font-size: 11px; color: #667788; }
.gauge-bar { margin-top: 8px; height: 4px; background: #152535; border-radius: 2px; overflow: hidden; }
.gauge-fill { height: 100%; border-radius: 2px; transition: width 0.5s, background 0.5s; }
</style>
