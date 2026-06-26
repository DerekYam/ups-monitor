<template>
  <div class="monitoring-page">
    <!-- Upper half: Topology + Info side by side -->
    <div class="upper-half">
      <div class="topo-area">
        <TopologyView :status="status" />
      </div>
      <div class="info-area">
        <UpsInfoPanel :status="status" />
      </div>
    </div>

    <!-- Event Log -->
    <EventLog :events="recentEvents" />

    <!-- Metering Grid -->
    <DigitalGauges :status="status" />

    <!-- Control bar: Status Indicators + Connect -->
    <StatusIndicators
      :status="status"
      :connected="connected"
      :ports="ports"
      @connect="onConnect"
      @connect-hid="onConnectHID"
      @disconnect="onDisconnect"
    />
  </div>
</template>

<script setup lang="ts">
import type { UPSStatus, AlertEvent } from '../types/ups'
import TopologyView from '../components/TopologyView.vue'
import UpsInfoPanel from '../components/UpsInfoPanel.vue'
import EventLog from '../components/EventLog.vue'
import DigitalGauges from '../components/DigitalGauges.vue'
import StatusIndicators from '../components/StatusIndicators.vue'

defineProps<{
  status: UPSStatus | null
  activeAlerts?: AlertEvent[]
  recentEvents: AlertEvent[]
  connected: boolean
  portName?: string
  ports: string[]
}>()
const emit = defineEmits<{
  (e: 'connect', payload: { port: string; baud: number }): void
  (e: 'connect-hid'): void
  (e: 'disconnect'): void
}>()

function onConnect(p: { port: string; baud: number }) {
  emit('connect', p)
}
function onDisconnect() {
  emit('disconnect')
}
function onConnectHID() {
  emit('connect-hid')
}
</script>

<style scoped>
.monitoring-page {
  display: flex;
  flex-direction: column;
  gap: 10px;
}
.upper-half {
  display: flex;
  gap: 10px;
  align-items: stretch;
}
.topo-area {
  flex: 1.5;
  min-width: 0;
}
.info-area {
  flex: 1;
  min-width: 0;
}
</style>
