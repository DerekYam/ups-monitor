<template>
  <div class="metering-grid">
    <div class="meter-card" v-for="g in gauges" :key="g.label">
      <div class="meter-accent" :style="{ background: g.color }"></div>
      <div class="meter-body">
        <div class="meter-label">{{ g.label }}</div>
        <div class="meter-value" :style="{ color: g.color, textShadow: `0 0 10px ${g.color}40` }">{{ g.value }}</div>
        <div class="meter-unit">{{ g.unit }}</div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { UPSStatus } from '../types/ups'

const props = defineProps<{ status: UPSStatus | null }>()

interface MeterData {
  label: string
  value: string
  unit: string
  color: string
}

const gauges = computed<MeterData[]>(() => {
  const s = props.status
  if (!s) return []
  return [
    { label: 'Input Voltage',  value: fmt1(s.inputVoltage),  unit: 'V',  color: '#39FF14' },
    { label: 'Output Voltage', value: fmt1(s.outputVoltage), unit: 'V',  color: '#00BFFF' },
    { label: 'Input Frequency',value: fmt1(s.inputFreq),    unit: 'Hz', color: '#39FF14' },
    { label: 'Temperature',    value: fmt1(s.temperature),  unit: '°C', color: '#FFA500' },
    { label: 'Load',           value: fmt0(s.loadPercent),  unit: '%',  color: '#FFA500' },
    { label: 'Battery',        value: fmt0(s.capacity),     unit: '%',  color: '#39FF14' },
  ]
})

function fmt0(v: number): string {
  return v != null ? Math.round(v).toString() : '--'
}
function fmt1(v: number): string {
  return v != null ? v.toFixed(1) : '--'
}
</script>

<style scoped>
.metering-grid {
  display: grid;
  grid-template-columns: repeat(6, 1fr);
  gap: 8px;
}
.meter-card {
  background: #0D1117;
  border: 1px solid #1a2a3a;
  border-radius: 6px;
  overflow: hidden;
  box-shadow: 0 2px 8px rgba(0,0,0,0.4);
  transition: border-color 0.3s;
}
.meter-card:hover {
  border-color: #2a3a4a;
}
.meter-accent {
  height: 3px;
  width: 100%;
}
.meter-body {
  padding: 12px 8px 10px;
  text-align: center;
}
.meter-label {
  font-size: 10px;
  color: #556677;
  text-transform: uppercase;
  letter-spacing: 0.5px;
  margin-bottom: 6px;
}
.meter-value {
  font-size: 24px;
  font-weight: 700;
  font-variant-numeric: tabular-nums;
  line-height: 1.1;
  font-family: 'Consolas', 'Courier New', monospace;
}
.meter-unit {
  font-size: 11px;
  color: #445566;
  margin-top: 3px;
}
</style>
