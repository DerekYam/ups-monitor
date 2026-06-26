<template>
  <div class="metering-grid">
    <div class="meter-card" v-for="g in gauges" :key="g.label">
      <div class="meter-label">{{ g.label }}</div>
      <div class="meter-row">
        <span class="meter-value" :style="{ color: g.color }">{{ g.value }}</span>
        <span class="meter-unit">{{ g.unit }}</span>
      </div>
    </div>

    <!-- UPS Info cards (same style) -->
    <div class="meter-card">
      <div class="meter-label">Manufacturer</div>
      <div class="meter-row"><span class="meter-value" style="color:#1565C0">{{ status?.manufacturer || '--' }}</span></div>
    </div>
    <div class="meter-card">
      <div class="meter-label">Model</div>
      <div class="meter-row"><span class="meter-value" style="color:#1565C0">{{ status?.model || '--' }}</span></div>
    </div>
    <div class="meter-card">
      <div class="meter-label">Version</div>
      <div class="meter-row"><span class="meter-value" style="color:#1565C0">{{ status?.version || '--' }}</span></div>
    </div>
    <div class="meter-card">
      <div class="meter-label">UPS Type</div>
      <div class="meter-row"><span class="meter-value" style="color:#1565C0">{{ status != null ? (status.upstype ? 'Online' : 'Standby') : '--' }}</span></div>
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

const COLOR = {
  normal: '#1565C0',
  success: '#2E7D32',
  warning: '#F9A825',
  critical: '#C62828',
  muted: '#9E9E9E',
}

const gauges = computed<MeterData[]>(() => {
  const s = props.status
  if (!s) return []

  const inputVoltColor = s.utilityFail ? COLOR.critical : COLOR.normal
  const outputVoltColor = s.upsFailed ? COLOR.critical : COLOR.normal
  const freqColor = s.utilityFail ? COLOR.warning : COLOR.normal
  const tempColor = s.temperature <= 0
    ? COLOR.muted
    : s.temperature > 55
      ? COLOR.critical
      : s.temperature > 45
        ? COLOR.warning
        : COLOR.success
  const loadColor = s.loadPercent > 95
    ? COLOR.critical
    : s.loadPercent > 80
      ? COLOR.warning
      : COLOR.success
  const battColor = s.capacity <= 0
    ? COLOR.muted
    : s.capacity < 30
      ? COLOR.critical
      : s.capacity < 50
        ? COLOR.warning
        : COLOR.success

  return [
    { label: 'Input Voltage',    value: fmt1(s.inputVoltage),  unit: 'V',  color: inputVoltColor },
    { label: 'Output Voltage',   value: fmt1(s.outputVoltage), unit: 'V',  color: outputVoltColor },
    { label: 'Input Frequency',  value: fmt1(s.inputFreq),     unit: 'Hz', color: freqColor },
    { label: 'Temperature',      value: s.temperature > 0 ? fmt1(s.temperature) : 'N/A', unit: '°C', color: tempColor },
    { label: 'Load',             value: fmt0(s.loadPercent),   unit: '%',  color: loadColor },
    { label: 'Battery Capacity', value: s.capacity > 0 ? fmt0(s.capacity) : '--',         unit: '%',  color: battColor },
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
  grid-template-columns: repeat(auto-fit, minmax(95px, 1fr));
  gap: 8px;
}
.meter-card {
  background: #FFFFFF;
  border: 1px solid #E0E0E0;
  border-radius: 6px;
  padding: 10px 8px;
  text-align: center;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
  transition: box-shadow 0.2s;
}
.meter-card:hover {
  box-shadow: 0 2px 8px rgba(0,0,0,0.12);
}
.meter-label {
  font-size: 11px;
  color: #616161;
  letter-spacing: 0.3px;
  margin-bottom: 6px;
  font-weight: 500;
}
.meter-row {
  display: flex;
  align-items: baseline;
  justify-content: center;
  gap: 4px;
}
.meter-value {
  font-size: 22px;
  font-weight: 700;
  color: #1565C0;
  font-variant-numeric: tabular-nums;
  line-height: 1.1;
  font-family: 'Consolas', 'Courier New', monospace;
}
.meter-unit {
  font-size: 11px;
  color: #9E9E9E;
}
</style>
