<template>
  <div class="ups-info-bar">
    <div class="ups-info-item">
      <div class="ups-info-label">Manufacturer</div>
      <div class="ups-info-value">{{ status?.manufacturer || '--' }}</div>
    </div>
    <div class="ups-info-item">
      <div class="ups-info-label">Model</div>
      <div class="ups-info-value">{{ status?.model || '--' }}</div>
    </div>
    <div class="ups-info-item">
      <div class="ups-info-label">Version</div>
      <div class="ups-info-value">{{ status?.version || '--' }}</div>
    </div>
    <div class="ups-info-item">
      <div class="ups-info-label">UPS Type</div>
      <div class="ups-info-value">{{ status != null ? (status.upstype ? 'Online' : 'Standby') : '--' }}</div>
    </div>
  </div>
</template>

<script setup lang="ts">
import type { UPSStatus } from '../types/ups'
defineProps<{ status: UPSStatus | null }>()
</script>

<style scoped>
.ups-info-bar {
  display: grid;
  grid-template-columns: repeat(4, 1fr);
  gap: 12px;
}
.ups-info-item {
  background: #FFFFFF;
  border: 1px solid #E0E0E0;
  border-radius: 6px;
  padding: 10px 8px;
  text-align: center;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
}
.ups-info-label {
  font-size: 10px;
  color: #757575;
  letter-spacing: 0.3px;
  margin-bottom: 5px;
  font-weight: 500;
  white-space: nowrap;
}
.ups-info-value {
  font-size: 15px;
  font-weight: 700;
  color: #1565C0;
  font-family: 'Consolas', 'Courier New', monospace;
  white-space: nowrap;
}
</style>
