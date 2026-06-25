<template>
  <div class="rated-params">
    <div class="rated-item">
      <span class="rated-label">Rated Voltage</span>
      <span class="rated-value">{{ fmt(status?.ratedVoltage) }} Vac</span>
    </div>
    <div class="rated-item">
      <span class="rated-label">Rated Frequency</span>
      <span class="rated-value">{{ fmt(status?.ratedFrequency) }} Hz</span>
    </div>
    <div class="rated-item">
      <span class="rated-label">Battery Voltage Rating</span>
      <span class="rated-value">{{ fmt(status?.ratedBattVoltage) }} Vdc</span>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { UPSStatus } from '../types/ups'
defineProps<{ status: UPSStatus | null }>()
function fmt(v: number | undefined): string {
  return v != null && v > 0 ? v.toFixed(1) : '--'
}
</script>

<style scoped>
.rated-params {
  display: flex; gap: 24px;
  padding: 12px 16px;
  background: #1a2a3a; border: 1px solid #2a3a4a; border-radius: 8px;
}
.rated-item { display: flex; flex-direction: column; gap: 4px; }
.rated-label { font-size: 11px; color: #667788; text-transform: uppercase; }
.rated-value { font-size: 18px; font-weight: 600; color: #4fc3f7; }
</style>
