<template>
  <div class="status-bar">
    <!-- Status pills -->
    <div class="indicators">
      <!-- AC Normal -->
      <div class="ind-pill" :class="{ active: acNormal }">
        <svg class="ind-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16">
          <path d="M8 1L3 9h3.5L6 15l5-8H7.5L8 1z" :fill="acNormal ? '#43A047' : '#9E9E9E'"/>
        </svg>
        <span class="ind-label" :style="{ color: acNormal ? '#43A047' : '#9E9E9E' }">AC Normal</span>
      </div>

      <!-- Battery Normal -->
      <div class="ind-pill" :class="{ active: batteryNormal }">
        <svg class="ind-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16">
          <rect x="2" y="5" width="10" height="7" rx="1.5" :stroke="batteryNormal ? '#43A047' : '#9E9E9E'" stroke-width="1.2" fill="none"/>
          <rect x="12" y="7" width="2" height="3" rx="0.5" :fill="batteryNormal ? '#43A047' : '#9E9E9E'"/>
          <rect x="4" y="7" width="6" height="3" rx="0.5" :fill="batteryNormal ? '#43A047' : '#9E9E9E'"/>
        </svg>
        <span class="ind-label" :style="{ color: batteryNormal ? '#43A047' : '#9E9E9E' }">Battery Normal</span>
      </div>

      <!-- Battery Bad -->
      <div class="ind-pill" :class="{ active: batteryBad }">
        <svg class="ind-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16">
          <rect x="2" y="5" width="10" height="7" rx="1.5" :stroke="batteryBad ? '#E53935' : '#9E9E9E'" stroke-width="1.2" fill="none"/>
          <rect x="12" y="7" width="2" height="3" rx="0.5" :fill="batteryBad ? '#E53935' : '#9E9E9E'"/>
          <rect x="4" y="7" width="6" height="3" rx="0.5" :fill="batteryBad ? '#E53935' : '#9E9E9E'"/>
          <path d="M8 9L8 6M8 10v1" :stroke="batteryBad ? '#E53935' : '#9E9E9E'" stroke-width="1.2" fill="none"/>
        </svg>
        <span class="ind-label" :style="{ color: batteryBad ? '#E53935' : '#9E9E9E' }">Battery Bad</span>
      </div>

      <!-- Bypass Mode -->
      <div class="ind-pill" :class="{ active: bypassMode }">
        <svg class="ind-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16">
          <path d="M2 12L8 4h3l-2 8" :stroke="bypassMode ? '#1E88E5' : '#9E9E9E'" stroke-width="1.3" fill="none" stroke-linecap="round"/>
          <path d="M8 4h6l-2 8" :stroke="bypassMode ? '#1E88E5' : '#9E9E9E'" stroke-width="1.3" fill="none" stroke-linecap="round" stroke-dasharray="2 1.5"/>
        </svg>
        <span class="ind-label" :style="{ color: bypassMode ? '#1E88E5' : '#9E9E9E' }">Bypass Mode</span>
      </div>

      <!-- UPS Testing -->
      <div class="ind-pill" :class="{ active: upsTesting }">
        <svg class="ind-icon" xmlns="http://www.w3.org/2000/svg" viewBox="0 0 16 16" width="16" height="16">
          <circle cx="8" cy="8" r="5" :stroke="upsTesting ? '#FB8C00' : '#9E9E9E'" stroke-width="1.2" fill="none"/>
          <path d="M8 5v4h2" :stroke="upsTesting ? '#FB8C00' : '#9E9E9E'" stroke-width="1.2" fill="none" stroke-linecap="round"/>
        </svg>
        <span class="ind-label" :style="{ color: upsTesting ? '#FB8C00' : '#9E9E9E' }">UPS Testing</span>
      </div>
    </div>

    <!-- Protocol badge -->
    <span v-if="connected" class="protocol-badge proto-hid">
      HID-MegaUSB
    </span>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { UPSStatus } from '../types/ups'

const props = defineProps<{
  status: UPSStatus | null
  connected: boolean
}>()

const acNormal = computed(() => props.status ? !props.status.utilityFail : false)
const batteryNormal = computed(() => props.status ? !props.status.batteryLow && !props.status.upsFailed && props.status.batteryStatus !== 2 : false)
const batteryBad = computed(() => props.status ? props.status.batteryLow || props.status.upsFailed : false)
const bypassMode = computed(() => props.status ? props.status.bypassActive : false)
const upsTesting = computed(() => props.status ? props.status.testInProgress : false)
</script>

<style scoped>
.status-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #FFFFFF;
  border: 1px solid #E0E0E0;
  border-radius: 8px;
  padding: 8px 12px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
}
.indicators {
  display: flex;
  gap: 10px;
  align-items: center;
  flex-wrap: wrap;
}
.ind-pill {
  display: flex;
  align-items: center;
  gap: 5px;
  padding: 5px 10px;
  border-radius: 4px;
  background: #FAFAFA;
  border: 1px solid transparent;
  opacity: 0.55;
  transition: all 0.25s ease;
}
.ind-pill.active {
  background: #FFFFFF;
  border-color: currentColor;
  box-shadow: 0 2px 5px rgba(0,0,0,0.10);
  opacity: 1;
  transform: translateY(-1px);
}
.ind-icon {
  display: block;
  flex-shrink: 0;
}
.ind-label {
  font-size: 11px;
  font-weight: 600;
  transition: color 0.3s;
  white-space: nowrap;
}
.protocol-badge {
  padding: 3px 10px;
  border-radius: 10px;
  font-size: 11px;
  font-weight: 600;
  white-space: nowrap;
}
.protocol-badge.proto-hid {
  background: #F3E5F5;
  color: #7B1FA2;
  border: 1px solid #CE93D8;
}
</style>
