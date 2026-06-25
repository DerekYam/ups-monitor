<template>
  <div class="monitoring-page">
    <!-- Area A: Rated Parameters -->
    <RatedParams :status="status" />

    <!-- Area B: UPS Info + Topology -->
    <div class="area-b">
      <UpsInfoPanel :status="status" />
      <TopologyView :status="status" />
    </div>

    <!-- Area C: Gauges + Status Lights -->
    <div class="area-c">
      <GaugeDashboard :status="status" />
      <StatusIndicators :status="status" />
    </div>

    <!-- Connection panel (shown when not connected) -->
    <div v-if="!connected" class="connect-panel">
      <h2>Connect to UPS</h2>
      <select v-model="selectedPort">
        <option value="">Select serial port...</option>
        <option v-for="p in ports" :key="p" :value="p">{{ p }}</option>
      </select>
      <button @click="onConnect" :disabled="!selectedPort">Connect</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref } from 'vue'
import type { UPSStatus } from '../types/ups'
import RatedParams from '../components/RatedParams.vue'
import UpsInfoPanel from '../components/UpsInfoPanel.vue'
import TopologyView from '../components/TopologyView.vue'
import GaugeDashboard from '../components/GaugeDashboard.vue'
import StatusIndicators from '../components/StatusIndicators.vue'

defineProps<{
  status: UPSStatus | null
  activeAlerts?: unknown[]
  connected: boolean
  portName?: string
  ports: string[]
}>()
const emit = defineEmits(['connect', 'disconnect'])
const selectedPort = ref('')

function onConnect() {
  emit('connect', { port: selectedPort.value, baud: 2400 })
}
</script>

<style scoped>
.monitoring-page { display: flex; flex-direction: column; gap: 16px; }
.area-b { display: flex; gap: 16px; }
.area-b > * { flex: 1; }
.connect-panel {
  background: #1a2a3a; border: 1px solid #2a3a4a; border-radius: 8px;
  padding: 24px; text-align: center;
}
.connect-panel select, .connect-panel button {
  margin: 8px; padding: 8px 16px;
  background: #152535; color: #e0e0e0; border: 1px solid #2a3a4a; border-radius: 4px;
}
.connect-panel button:not(:disabled) { background: #1565c0; cursor: pointer; }
</style>
