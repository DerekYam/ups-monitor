<template>
  <header class="top-header">
    <div class="header-title">UPS Monitor</div>
    <div class="event-stream">
      <div class="event-item" v-for="(event, i) in events" :key="i">
        <span class="event-time">{{ formatTime(event.timestamp) }}</span>
        <span class="event-level" :class="event.level">{{ event.level }}</span>
        <span class="event-msg">{{ event.message }}</span>
      </div>
      <div v-if="events.length === 0" class="event-empty">No events</div>
    </div>
    <div class="connection-badge" :class="{ connected }">
      {{ connected ? '● ' + portName : '● Disconnected' }}
    </div>
  </header>
</template>

<script setup lang="ts">
import type { AlertEvent } from '../types/ups'

defineProps<{ events: AlertEvent[]; connected: boolean; portName?: string }>()

function formatTime(ts: string): string {
  const d = new Date(ts)
  return d.toLocaleTimeString()
}
</script>

<style scoped>
.top-header {
  display: flex; align-items: center; gap: 16px;
  padding: 0 16px; height: 40px;
  background: #FFFFFF; border-bottom: 1px solid #E0E0E0;
  font-size: 12px;
  box-shadow: 0 1px 2px rgba(0,0,0,0.06);
}
.header-title { font-weight: 700; color: #1565C0; white-space: nowrap; font-size: 14px; letter-spacing: 0.3px; }
.event-stream { flex: 1; display: flex; gap: 16px; overflow-x: auto; }
.event-item { white-space: nowrap; display: flex; gap: 6px; }
.event-time { color: #BDBDBD; }
.event-level.warning { color: #FB8C00; }
.event-level.critical { color: #E53935; }
.event-level.info { color: #43A047; }
.event-msg { color: #757575; }
.event-empty { color: #E0E0E0; }
.connection-badge { padding: 2px 10px; border-radius: 10px; background: #F5F5F5; color: #9E9E9E; font-size: 11px; white-space: nowrap; }
.connection-badge.connected { background: #E8F5E9; color: #2E7D32; }
</style>
