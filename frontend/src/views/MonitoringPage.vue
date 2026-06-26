<template>
  <div class="monitoring-page">
    <!-- Topology (full width) -->
    <TopologyView :status="status" />

    <!-- UPS Information -->
    <UpsInfoPanel :status="status" />

    <!-- Metering Grid -->
    <DigitalGauges :status="status" />

    <!-- Status Indicators -->
    <StatusIndicators :status="status" :connected="connected" />

    <!-- Event Log -->
    <EventLog :events="recentEvents" />
  </div>
</template>

<script setup lang="ts">
import type { UPSStatus, AlertEvent } from '../types/ups'
import TopologyView from '../components/TopologyView.vue'
import EventLog from '../components/EventLog.vue'
import DigitalGauges from '../components/DigitalGauges.vue'
import UpsInfoPanel from '../components/UpsInfoPanel.vue'
import StatusIndicators from '../components/StatusIndicators.vue'

defineProps<{
  status: UPSStatus | null
  activeAlerts?: AlertEvent[]
  recentEvents: AlertEvent[]
  connected: boolean
  portName?: string
  protocolType?: string
  autoDetected?: boolean
}>()
</script>

<style scoped>
.monitoring-page {
  display: flex;
  flex-direction: column;
  gap: 8px;
}
</style>
