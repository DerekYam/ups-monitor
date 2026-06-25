<template>
  <div class="log-page">
    <div class="log-header">
      <h2>Alert History</h2>
      <select v-model="filterLevel" @change="loadPage(1)">
        <option value="">All Levels</option>
        <option value="info">Info</option>
        <option value="warning">Warning</option>
        <option value="critical">Critical</option>
      </select>
    </div>

    <table class="log-table">
      <thead>
        <tr>
          <th>Time</th>
          <th>Level</th>
          <th>Code</th>
          <th>Message</th>
          <th>Status</th>
        </tr>
      </thead>
      <tbody>
        <tr v-for="alert in alerts" :key="alert.id" :class="'row-' + alert.level">
          <td>{{ formatTime(alert.timestamp) }}</td>
          <td><span class="level-badge" :class="alert.level">{{ alert.level }}</span></td>
          <td>{{ alert.code }}</td>
          <td>{{ alert.message }}</td>
          <td>
            <span v-if="alert.resolved" class="resolved-tag">Resolved</span>
            <span v-else class="active-tag">Active</span>
          </td>
        </tr>
        <tr v-if="alerts.length === 0">
          <td colspan="5" class="empty">No alerts</td>
        </tr>
      </tbody>
    </table>

    <div class="pagination">
      <button :disabled="page <= 1" @click="loadPage(page - 1)">Prev</button>
      <span>Page {{ page }} / {{ totalPages }}</span>
      <button :disabled="page >= totalPages" @click="loadPage(page + 1)">Next</button>
    </div>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted, watch } from 'vue'
import type { AlertEvent } from '../types/ups'

const alerts = ref<AlertEvent[]>([])
const page = ref(1)
const total = ref(0)
const pageSize = 50
const filterLevel = ref('')
const totalPages = ref(1)

onMounted(() => loadPage(1))

watch(total, () => {
  totalPages.value = Math.max(1, Math.ceil(total.value / pageSize))
})

async function loadPage(p: number) {
  try {
    const result = await window.go.main.App.GetAlerts(filterLevel.value, p, pageSize)
    alerts.value = result.alerts || []
    total.value = result.total
    page.value = p
  } catch (e) {
    console.error('GetAlerts error:', e)
  }
}

function formatTime(ts: string): string {
  if (!ts) return ''
  const d = new Date(ts)
  return d.toLocaleString()
}
</script>

<style scoped>
.log-page {
  color: #424242;
  padding: 16px;
}
.log-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 16px;
}
.log-header h2 {
  font-size: 16px;
  margin: 0;
  color: #424242;
}
.log-header select {
  padding: 6px 12px;
  background: #FFFFFF;
  color: #424242;
  border: 1px solid #E0E0E0;
  border-radius: 4px;
}
.log-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 12px;
  background: #FFFFFF;
  border-radius: 8px;
  overflow: hidden;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
}
.log-table th {
  text-align: left;
  padding: 10px 12px;
  color: #9E9E9E;
  border-bottom: 1px solid #E0E0E0;
  background: #FAFAFA;
}
.log-table td {
  padding: 8px 12px;
  border-bottom: 1px solid #F5F5F5;
}
.row-critical { background: rgba(229,57,53,0.04); }
.row-warning { background: rgba(251,140,0,0.03); }
.level-badge {
  display: inline-block;
  padding: 1px 8px;
  border-radius: 8px;
  font-size: 10px;
  text-transform: uppercase;
  font-weight: 600;
}
.level-badge.critical {
  background: #b71c1c;
  color: #ef9a9a;
}
.level-badge.warning {
  background: #e65100;
  color: #ffe0b2;
}
.level-badge.info {
  background: #1b5e20;
  color: #a5d6a7;
}
.resolved-tag {
  color: #4caf50;
  font-size: 11px;
}
.active-tag {
  color: #ff9800;
  font-size: 11px;
}
.empty {
  text-align: center;
  color: #555;
  padding: 40px;
}
.pagination {
  display: flex;
  gap: 16px;
  align-items: center;
  justify-content: center;
  margin-top: 16px;
  font-size: 13px;
}
.pagination button {
  padding: 6px 16px;
  background: #FFFFFF;
  color: #424242;
  border: 1px solid #E0E0E0;
  border-radius: 4px;
  cursor: pointer;
}
.pagination button:disabled {
  opacity: 0.3;
  cursor: default;
}
</style>
