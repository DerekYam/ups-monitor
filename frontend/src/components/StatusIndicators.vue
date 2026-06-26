<template>
  <div class="control-bar">
    <!-- Status indicators -->
    <div class="indicators">
      <div class="ind-item" v-for="ind in indicators" :key="ind.label">
        <svg class="ind-icon" viewBox="0 0 16 16" width="16" height="16">
          <component :is="ind.icon" :color="ind.color" />
        </svg>
        <span class="ind-label" :style="{ color: ind.color }">{{ ind.label }}</span>
      </div>
    </div>

    <!-- Connect controls -->
    <div class="connect-controls">
      <button v-if="!connected" class="btn-hid" @click="onConnectHID">
        🔌 Connect HID
      </button>
      <span class="port-label">COM:</span>
      <select v-model="localPort" class="port-select">
        <option value="">选择端口...</option>
        <option v-for="p in ports" :key="p" :value="p">{{ p }}</option>
      </select>
      <button v-if="!connected" class="btn-connect" :disabled="!localPort" @click="onConnect">
        连接 / Connect
      </button>
      <button v-else class="btn-disconnect" @click="onDisconnect">
        断开 / Disconnect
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
  (e: 'connect-hid'): void
  (e: 'disconnect'): void
}>()

const localPort = ref('')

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
    { label: 'AC Normal',   icon: LightningIcon,  color: '#E0E0E0' },
    { label: 'Battery Ok',  icon: BatteryIcon,    color: '#E0E0E0' },
    { label: 'Battery Bad', icon: BatteryWarnIcon, color: '#E0E0E0' },
    { label: 'Bypass Mode', icon: BypassIcon,     color: '#E0E0E0' },
    { label: 'UPS Test',    icon: TestIcon,       color: '#E0E0E0' },
  ]
  return [
    { label: 'AC Normal',   icon: LightningIcon,  color: !s.utilityFail ? '#43A047' : '#E0E0E0' },
    { label: 'Battery Ok',  icon: BatteryIcon,    color: !s.batteryLow && !s.upsFailed && s.batteryStatus !== 2 ? '#43A047' : '#E0E0E0' },
    { label: 'Battery Bad', icon: BatteryWarnIcon, color: s.batteryLow || s.upsFailed ? '#E53935' : '#E0E0E0' },
    { label: 'Bypass Mode', icon: BypassIcon,     color: s.bypassActive ? '#1E88E5' : '#E0E0E0' },
    { label: 'UPS Test',    icon: TestIcon,       color: s.testInProgress ? '#FB8C00' : '#E0E0E0' },
  ]
})

function onConnect() {
  if (!localPort.value) return
  emit('connect', { port: localPort.value, baud: 2400 })
}
function onConnectHID() {
  emit('connect-hid')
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
  background: #FFFFFF;
  border: 1px solid #E0E0E0;
  border-radius: 8px;
  padding: 8px 16px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
}
.indicators {
  display: flex;
  gap: 18px;
  align-items: center;
}
.ind-item {
  display: flex;
  align-items: center;
  gap: 5px;
}
.ind-icon {
  display: block;
  flex-shrink: 0;
}
.ind-label {
  font-size: 11px;
  transition: color 0.3s;
  white-space: nowrap;
  color: #757575;
}
.connect-controls {
  display: flex;
  gap: 6px;
  align-items: center;
}
.port-label {
  font-size: 11px;
  color: #9E9E9E;
}
.port-select {
  padding: 5px 8px;
  background: #F5F5F5;
  color: #424242;
  border: 1px solid #E0E0E0;
  border-radius: 4px;
  font-size: 12px;
  font-family: 'Segoe UI', Roboto, sans-serif;
  cursor: pointer;
}
.port-select:focus {
  outline: none;
  border-color: #1565C0;
}
.btn-connect, .btn-disconnect {
  padding: 5px 16px;
  border: none;
  border-radius: 4px;
  font-size: 12px;
  font-weight: 600;
  cursor: pointer;
  transition: background 0.2s, box-shadow 0.2s;
  font-family: 'Segoe UI', Roboto, sans-serif;
}
.btn-connect {
  background: #1565C0;
  color: #FFFFFF;
}
.btn-connect:hover {
  background: #0D47A1;
  box-shadow: 0 2px 4px rgba(21,101,192,0.3);
}
.btn-connect:disabled {
  background: #E0E0E0;
  color: #9E9E9E;
  cursor: default;
  box-shadow: none;
}
.btn-disconnect {
  background: #E53935;
  color: #FFFFFF;
}
.btn-disconnect:hover {
  background: #C62828;
  box-shadow: 0 2px 4px rgba(229,57,53,0.3);
}
</style>
