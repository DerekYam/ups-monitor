<template>
  <div class="digital-gauges">
    <div class="gauge-card" v-for="g in gauges" :key="g.label">
      <div class="accent-bar" :style="{ background: g.color }"></div>
      <div class="card-body">
        <div class="gauge-label">{{ g.label }}</div>
        <div class="gauge-value" :style="{ color: g.color }">{{ g.value }}</div>
        <div class="gauge-unit">{{ g.unit }}</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { UPSStatus } from '../types/ups'

const props = defineProps<{ status: UPSStatus | null }>()

interface GaugeData {
  label: string
  value: string
  unit: string
  color: string
}

const gauges = computed<GaugeData[]>(() => {
  const s = props.status
  if (!s) return []
  return [
    { label: 'Input Voltage',  value: fmt(s.inputVoltage),   unit: 'V',  color: '#42a5f5' },
    { label: 'Output Voltage', value: fmt(s.outputVoltage),  unit: 'V',  color: '#7e57c2' },
    { label: 'Input Frequency',value: fmt1(s.inputFreq),     unit: 'Hz', color: '#26c6da' },
    { label: 'Temperature',    value: fmt1(s.temperature),   unit: '°C', color: '#ef5350' },
    { label: 'Load %',         value: fmt0(s.loadPercent),   unit: '%',  color: '#ffa726' },
    { label: 'Battery',        value: fmt0(s.capacity),      unit: '%',  color: '#66bb6a' },
  ]
})

function fmt0(v: number): string {
  return v != null ? Math.round(v).toString() : '--'
}
function fmt1(v: number): string {
  return v != null ? v.toFixed(1) : '--'
}
function fmt(v: number): string {
  return v != null ? Math.round(v).toString() : '--'
}
</script>

<style scoped>
.digital-gauges {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 10px;
}
.gauge-card {
  background: #1a2a3a;
  border: 1px solid #2a3a4a;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0,0,0,0.3);
  transition: border-color 0.3s;
}
.gauge-card:hover {
  border-color: #3a4a5a;
}
.accent-bar {
  height: 4px;
  width: 100%;
}
.card-body {
  padding: 14px 12px 12px;
  text-align: center;
}
.gauge-label {
  font-size: 10px;
  color: #667788;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  margin-bottom: 6px;
}
.gauge-value {
  font-size: 26px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  line-height: 1.1;
}
.gauge-unit {
  font-size: 12px;
  color: #556677;
  margin-top: 4px;
}
</style>
