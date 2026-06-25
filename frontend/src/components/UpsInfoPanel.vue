<template>
  <div class="ups-info">
    <h3>UPS Information</h3>
    <table>
      <tr>
        <td class="label">Manufacturer</td>
        <td class="value neon">{{ status?.manufacturer || '--' }}</td>
      </tr>
      <tr>
        <td class="label">Version</td>
        <td class="value neon">{{ status?.version || '--' }}</td>
      </tr>
      <tr>
        <td class="label">Model</td>
        <td class="value neon">{{ status?.model || '--' }}</td>
      </tr>
      <tr>
        <td class="label">Time on Battery</td>
        <td class="value dim">-- : -- : --</td>
      </tr>
      <tr>
        <td class="label">Shutdown Countdown</td>
        <td class="value dim">--</td>
      </tr>
      <tr>
        <td class="label">Est. Remaining Time</td>
        <td class="value dim">--</td>
      </tr>
    </table>
  </div>
</template>

<script setup lang="ts">
import type { UPSStatus } from '../types/ups'
defineProps<{ status: UPSStatus | null }>()
</script>

<style scoped>
.ups-info {
  background: #0D1117;
  border: 1px solid #1a2a3a;
  border-radius: 8px;
  padding: 16px;
  box-shadow: 0 2px 12px rgba(0,0,0,0.4);
}
.ups-info h3 {
  font-size: 12px;
  color: #556677;
  text-transform: uppercase;
  letter-spacing: 1px;
  margin-bottom: 16px;
  padding-bottom: 8px;
  border-bottom: 1px solid #1a2a3a;
}
table {
  width: 100%;
  font-size: 13px;
  border-collapse: collapse;
}
tr { border-bottom: 1px solid #0d1a24; }
tr:last-child { border-bottom: none; }
td {
  padding: 8px 4px;
}
td.label {
  color: #556677;
  width: 140px;
  font-size: 11px;
  text-transform: uppercase;
  letter-spacing: 0.3px;
}
td.value.neon {
  color: #39FF14;
  font-family: 'Consolas', 'Courier New', monospace;
  font-weight: 600;
  text-shadow: 0 0 8px rgba(57,255,20,0.3);
}
td.value.dim {
  color: #333;
  font-family: 'Consolas', 'Courier New', monospace;
}
</style>
