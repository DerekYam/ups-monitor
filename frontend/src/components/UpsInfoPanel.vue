<template>
  <div class="ups-info">
    <h3>UPS 信息 / UPS Information</h3>
    <table>
      <tr>
        <td class="label">制造商 / Manufacturer</td>
        <td class="value primary">{{ status?.manufacturer || '--' }}</td>
      </tr>
      <tr>
        <td class="label">版本 / Version</td>
        <td class="value primary">{{ status?.version || '--' }}</td>
      </tr>
      <tr>
        <td class="label">型号 / Model</td>
        <td class="value primary">{{ status?.model || '--' }}</td>
      </tr>
      <tr>
        <td class="label">类型 / UPS Type</td>
        <td class="value primary">{{ status != null ? (status.upstype ? '在线式 / Online' : '后备式 / Standby') : '--' }}</td>
      </tr>
      <tr>
        <td class="label">电池运行时间 / Time on Battery</td>
        <td class="value dim">-- : -- : --</td>
      </tr>
      <tr>
        <td class="label">关机倒计时 / Shutdown Countdown</td>
        <td class="value dim">--</td>
      </tr>
      <tr>
        <td class="label">预估剩余时间 / Est. Remaining Time</td>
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
  background: #FFFFFF;
  border: 1px solid #E0E0E0;
  border-radius: 8px;
  padding: 16px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
}
.ups-info h3 {
  font-size: 12px;
  color: #757575;
  letter-spacing: 0.5px;
  margin-bottom: 14px;
  padding-bottom: 8px;
  border-bottom: 1px solid #EEEEEE;
}
table {
  width: 100%;
  font-size: 13px;
  border-collapse: collapse;
}
tr { border-bottom: 1px solid #F5F5F5; }
tr:last-child { border-bottom: none; }
td {
  padding: 7px 4px;
}
td.label {
  color: #9E9E9E;
  width: 150px;
  font-size: 11px;
}
td.value.primary {
  color: #1565C0;
  font-family: 'Consolas', 'Courier New', monospace;
  font-weight: 600;
}
td.value.dim {
  color: #E0E0E0;
  font-family: 'Consolas', 'Courier New', monospace;
}
</style>
