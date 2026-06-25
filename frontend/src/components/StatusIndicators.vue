<template>
  <div class="status-indicators">
    <div class="indicator" v-for="ind in indicators" :key="ind.label">
      <span class="ind-dot" :class="ind.cls"></span>
      <span class="ind-label">{{ ind.label }}</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { UPSStatus } from '../types/ups'

const props = defineProps<{ status: UPSStatus | null }>()

const indicators = computed(() => {
  const s = props.status
  if (!s) return [
    { label: 'AC Normal',   cls: 'inactive' },
    { label: 'Battery Ok',  cls: 'inactive' },
    { label: 'Battery Bad', cls: 'inactive' },
    { label: 'Bypass Mode', cls: 'inactive' },
    { label: 'UPS Test',    cls: 'inactive' },
  ]
  return [
    { label: 'AC Normal',   cls: !s.utilityFail ? 'active-green' : 'inactive' },
    { label: 'Battery Ok',  cls: !s.batteryLow && !s.upsFailed && s.batteryStatus !== 2 ? 'active-green' : 'inactive' },
    { label: 'Battery Bad', cls: s.batteryLow || s.upsFailed ? 'active-red' : 'inactive' },
    { label: 'Bypass Mode', cls: s.bypassActive ? 'active-blue' : 'inactive' },
    { label: 'UPS Test',    cls: s.testInProgress ? 'active-yellow' : 'inactive' },
  ]
})
</script>

<style scoped>
.status-indicators {
  display: flex;
  gap: 28px;
  justify-content: center;
  padding: 14px 16px;
  background: #1a2a3a;
  border: 1px solid #2a3a4a;
  border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.3);
}
.indicator {
  display: flex;
  align-items: center;
  gap: 8px;
}
.ind-dot {
  width: 14px;
  height: 14px;
  border-radius: 50%;
  transition: background 0.3s, box-shadow 0.3s;
}
.ind-dot.active-green {
  background: #4caf50;
  box-shadow: 0 0 10px rgba(76,175,80,0.7), 0 0 20px rgba(76,175,80,0.3);
}
.ind-dot.active-red {
  background: #f44336;
  box-shadow: 0 0 10px rgba(244,67,54,0.7), 0 0 20px rgba(244,67,54,0.3);
}
.ind-dot.active-blue {
  background: #2196f3;
  box-shadow: 0 0 10px rgba(33,150,243,0.7), 0 0 20px rgba(33,150,243,0.3);
}
.ind-dot.active-yellow {
  background: #ffc107;
  box-shadow: 0 0 10px rgba(255,193,7,0.7), 0 0 20px rgba(255,193,7,0.3);
}
.ind-dot.inactive {
  background: #333;
  box-shadow: none;
}
.ind-label {
  font-size: 12px;
  color: #8899aa;
}
</style>
