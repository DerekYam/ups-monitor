<template>
  <div class="status-bar">
    <!-- Status pills -->
    <div class="indicators">
      <div class="ind-pill" v-for="ind in indicators" :key="ind.label" :class="{ active: ind.active }">
        <svg class="ind-icon" viewBox="0 0 16 16" width="16" height="16">
          <component :is="ind.icon" :color="ind.color" />
        </svg>
        <span class="ind-label" :style="{ color: ind.active ? ind.color : '#9E9E9E' }">{{ ind.label }}</span>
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

const LightningIcon = {
  template: '<path d="M8 1L3 9h3.5L6 15l5-8H7.5L8 1z" :fill="color"/>',
  props: ['color']
}
const BatteryIcon = {
  template: '<rect x="2" y="5" width="10" height="7" rx="1.5" :stroke="color" stroke-width="1.2" fill="none"/><rect x="12" y="7" width="2" height="3" rx="0.5" :fill="color"/><rect x="4" y="7" width="6" height="3" rx="0.5" :fill="color"/>',
  props: ['color']
}
const BatteryWarnIcon = {
  template: '<rect x="2" y="5" width="10" height="7" rx="1.5" :stroke="color" stroke-width="1.2" fill="none"/><rect x="12" y="7" width="2" height="3" rx="0.5" :fill="color"/><rect x="4" y="7" width="6" height="3" rx="0.5" :fill="color"/><path d="M8 9L8 6M8 10v1" :stroke="color" stroke-width="1.2" fill="none"/>',
  props: ['color']
}
const BypassIcon = {
  template: '<path d="M2 12L8 4h3l-2 8" :stroke="color" stroke-width="1.3" fill="none" stroke-linecap="round"/><path d="M8 4h6l-2 8" :stroke="color" stroke-width="1.3" fill="none" stroke-linecap="round" stroke-dasharray="2 1.5"/>',
  props: ['color']
}
const TestIcon = {
  template: '<circle cx="8" cy="8" r="5" :stroke="color" stroke-width="1.2" fill="none"/><path d="M8 5v4h2" :stroke="color" stroke-width="1.2" fill="none" stroke-linecap="round"/>',
  props: ['color']
}

const indicators = computed(() => {
  const s = props.status
  if (!s) return [
    { label: 'AC Normal',   icon: LightningIcon,  color: '#43A047', active: false },
    { label: 'Battery Normal', icon: BatteryIcon, color: '#43A047', active: false },
    { label: 'Battery Bad', icon: BatteryWarnIcon, color: '#E53935', active: false },
    { label: 'Bypass Mode', icon: BypassIcon,     color: '#1E88E5', active: false },
    { label: 'UPS Testing', icon: TestIcon,       color: '#FB8C00', active: false },
  ]
  const acNormal = !s.utilityFail
  const batteryNormal = !s.batteryLow && !s.upsFailed && s.batteryStatus !== 2
  return [
    { label: 'AC Normal',      icon: LightningIcon,  color: '#43A047', active: acNormal },
    { label: 'Battery Normal', icon: BatteryIcon,    color: '#43A047', active: batteryNormal },
    { label: 'Battery Bad',    icon: BatteryWarnIcon, color: '#E53935', active: s.batteryLow || s.upsFailed },
    { label: 'Bypass Mode',    icon: BypassIcon,     color: '#1E88E5', active: s.bypassActive },
    { label: 'UPS Testing',    icon: TestIcon,       color: '#FB8C00', active: s.testInProgress },
  ]
})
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
