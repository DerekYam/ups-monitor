<template>
  <div class="metering-grid">
    <div class="meter-card" v-for="g in gauges" :key="g.label">
      <div class="meter-accent" :style="{ background: g.color }"></div>
      <div class="meter-body">
        <div class="meter-label">{{ g.label }}</div>
        <div class="meter-value" :style="{ color: g.color }">{{ g.value }}</div>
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
    { label: '输入电压 / Input V', value: fmt1(s.inputVoltage),  unit: 'V',  color: '#1565C0' },
    { label: '输出电压 / Output V', value: fmt1(s.outputVoltage), unit: 'V',  color: '#7B1FA2' },
    { label: '输入频率 / Input Freq', value: fmt1(s.inputFreq), unit: 'Hz', color: '#00838F' },
    { label: '电池电压 / Batt V', value: fmt1(s.batteryVoltage), unit: 'V',  color: '#FBC02D' },
    { label: '温度 / Temp',    value: s.temperature > 0 ? fmt1(s.temperature) : '--',  unit: '°C', color: '#D32F2F' },
    { label: '负载 / Load',   value: fmt0(s.loadPercent),  unit: '%',   color: '#E65100' },
    { label: '电池容量 / Battery', value: s.capacity > 0 ? fmt0(s.capacity) : '--',     unit: '%',   color: '#2E7D32' },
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
  grid-template-columns: repeat(auto-fit, minmax(120px, 1fr));
  gap: 8px;
}
.meter-card {
  background: #FFFFFF;
  border: 1px solid #E0E0E0;
  border-radius: 6px;
  overflow: hidden;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
  transition: box-shadow 0.2s;
}
.meter-card:hover {
  box-shadow: 0 2px 8px rgba(0,0,0,0.12);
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
  color: #9E9E9E;
  letter-spacing: 0.3px;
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
  color: #BDBDBD;
  margin-top: 3px;
}
</style>
