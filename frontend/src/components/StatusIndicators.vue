<template>
  <div class="status-indicators">
    <div class="indicator" v-for="ind in indicators" :key="ind.label">
      <span class="ind-dot" :class="{ active: ind.active, inactive: !ind.active }"></span>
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
    { label: 'AC Normal', active: false },
    { label: 'Battery Normal', active: false },
    { label: 'Battery Bad', active: false },
    { label: 'Bypass Mode', active: false },
    { label: 'UPS Testing', active: false },
  ]
  return [
    { label: 'AC Normal', active: !s.utilityFail },
    { label: 'Battery Normal', active: !s.batteryLow && !s.upsFailed && s.batteryStatus !== 2 },
    { label: 'Battery Bad', active: s.batteryLow || s.upsFailed },
    { label: 'Bypass Mode', active: s.bypassActive },
    { label: 'UPS Testing', active: s.testInProgress },
  ]
})
</script>

<style scoped>
.status-indicators {
  display: flex; gap: 24px; justify-content: center;
  padding: 16px; background: #1a2a3a;
  border: 1px solid #2a3a4a; border-radius: 8px;
}
.indicator { display: flex; align-items: center; gap: 8px; }
.ind-dot {
  width: 14px; height: 14px; border-radius: 50%;
  transition: background 0.3s, box-shadow 0.3s;
}
.ind-dot.active { background: #4caf50; box-shadow: 0 0 8px rgba(76,175,80,0.5); }
.ind-dot.inactive { background: #333; }
.ind-label { font-size: 12px; color: #8899aa; }
</style>
