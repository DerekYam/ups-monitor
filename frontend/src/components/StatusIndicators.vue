<template>
  <div class="control-bar">
    <!-- Status indicators left side -->
    <div class="indicators">
      <div class="ind-item" v-for="ind in indicators" :key="ind.label">
        <svg class="ind-icon" viewBox="0 0 16 16" width="16" height="16">
          <component :is="ind.icon" :color="ind.color" />
        </svg>
        <span class="ind-label" :style="{ color: ind.color }">{{ ind.label }}</span>
      </div>
    </div>

    <!-- Connect controls right side -->
    <div class="connect-controls">
      <select v-model="localPort" class="port-select">
        <option value="">COM port...</option>
        <option v-for="p in ports" :key="p" :value="p">{{ p }}</option>
      </select>
      <button v-if="!connected" class="btn-connect" :disabled="!localPort" @click="onConnect">
        Connect
      </button>
      <button v-else class="btn-disconnect" @click="onDisconnect">
        Disconnect
      </button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import type { UPSStatus } from '../types/ups'

const props = defineProps<{
  status: UPSStatus | null
  connected: boolean
  ports: string[]
}>()
const emit = defineEmits<{
  (e: 'connect', payload: { port: string; baud: number }): void
  (e: 'disconnect'): void
}>()

const localPort = ref('')

// SVG icon components
const LightningIcon = {
  template: '<path d="M8 1L3 9h3.5L6 15l5-8H7.5L8 1z" :fill="color" fill-opacity="0.9"/>',
  props: ['color']
}
const BatteryIcon = {
  template: '<rect x="2" y="5" width="10" height="7" rx="1.5" :stroke="color" stroke-width="1.2" fill="none"/><rect x="12" y="7" width="2" height="3" rx="0.5" :fill="color"/><rect x="4" y="7" width="6" height="3" rx="0.5" :fill="color" fill-opacity="0.8"/>',
  props: ['color']
}
const BatteryWarnIcon = {
  template: '<rect x="2" y="5" width="10" height="7" rx="1.5" :stroke="color" stroke-width="1.2" fill="none"/><rect x="12" y="7" width="2" height="3" rx="0.5" :fill="color"/><rect x="4" y="7" width="6" height="3" rx="0.5" :fill="color" fill-opacity="0.8"/><path d="M8 9L8 6M8 10v1" :stroke="color" stroke-width="1.2" fill="none"/>',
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
    { label: 'AC Normal',   icon: LightningIcon,  color: '#333' },
    { label: 'Battery Ok',  icon: BatteryIcon,    color: '#333' },
    { label: 'Battery Bad', icon: BatteryWarnIcon, color: '#333' },
    { label: 'Bypass Mode', icon: BypassIcon,     color: '#333' },
    { label: 'UPS Test',    icon: TestIcon,       color: '#333' },
  ]
  return [
    { label: 'AC Normal',   icon: LightningIcon,  color: !s.utilityFail ? '#39FF14' : '#333' },
    { label: 'Battery Ok',  icon: BatteryIcon,    color: !s.batteryLow && !s.upsFailed && s.batteryStatus !== 2 ? '#39FF14' : '#333' },
    { label: 'Battery Bad', icon: BatteryWarnIcon, color: s.batteryLow || s.upsFailed ? '#ff1744' : '#333' },
    { label: 'Bypass Mode', icon: BypassIcon,     color: s.bypassActive ? '#00BFFF' : '#333' },
    { label: 'UPS Test',    icon: TestIcon,       color: s.testInProgress ? '#FFA500' : '#333' },
  ]
})

function onConnect() {
  if (!localPort.value) return
  emit('connect', { port: localPort.value, baud: 2400 })
}
function onDisconnect() {
  emit('disconnect')
}
</script>

<style scoped>
.control-bar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #0D1117;
  border: 1px solid #1a2a3a;
  border-radius: 8px;
  padding: 10px 16px;
  box-shadow: 0 2px 12px rgba(0,0,0,0.4);
}
.indicators {
  display: flex;
  gap: 20px;
  align-items: center;
}
.ind-item {
  display: flex;
  align-items: center;
  gap: 6px;
}
.ind-icon {
  display: block;
  flex-shrink: 0;
}
.ind-label {
  font-size: 11px;
  transition: color 0.3s;
  white-space: nowrap;
}
.connect-controls {
  display: flex;
  gap: 8px;
  align-items: center;
}
.port-select {
  padding: 5px 10px;
  background: #0D1117;
  color: #8899aa;
  border: 1px solid #1a2a3a;
  border-radius: 4px;
  font-size: 12px;
  font-family: 'Segoe UI', sans-serif;
  cursor: pointer;
}
.port-select:focus {
  outline: none;
  border-color: #39FF14;
}
.btn-connect, .btn-disconnect {
  padding: 5px 16px;
  border: none;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.2s, box-shadow 0.2s;
  font-family: 'Segoe UI', sans-serif;
}
.btn-connect {
  background: #39FF14;
  color: #000;
}
.btn-connect:hover {
  background: #2ee010;
  box-shadow: 0 0 12px rgba(57,255,20,0.4);
}
.btn-connect:disabled {
  background: #1a3a1a;
  color: #3a5a3a;
  cursor: default;
  box-shadow: none;
}
.btn-disconnect {
  background: #ff1744;
  color: #fff;
}
.btn-disconnect:hover {
  background: #d50000;
  box-shadow: 0 0 12px rgba(255,23,68,0.3);
}
</style>
