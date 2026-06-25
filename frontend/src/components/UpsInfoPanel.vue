<template>
  <div class="ups-info">
    <h3>UPS Information</h3>
    <table>
      <tr><td>Manufacturer</td><td>{{ status?.manufacturer || '--' }}</td></tr>
      <tr><td>Model</td><td>{{ status?.model || '--' }}</td></tr>
      <tr><td>Version</td><td>{{ status?.version || '--' }}</td></tr>
      <tr><td>Time on Battery</td><td>--</td></tr>
      <tr><td>Shutdown Countdown</td><td>--</td></tr>
      <tr><td>Est. Remaining Time</td><td>--</td></tr>
    </table>
  </div>
</template>

<script setup lang="ts">
import type { UPSStatus } from '../types/ups'
defineProps<{ status: UPSStatus | null }>()
</script>

<style scoped>
.ups-info {
  padding: 16px; background: #1a2a3a;
  border: 1px solid #2a3a4a; border-radius: 8px;
}
.ups-info h3 { font-size: 13px; color: #667788; margin-bottom: 12px; }
table { width: 100%; font-size: 13px; }
td { padding: 4px 0; }
td:first-child { color: #667788; width: 140px; }
td:last-child { color: #e0e0e0; font-family: monospace; }
</style>
