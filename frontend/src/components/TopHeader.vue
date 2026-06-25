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
  padding: 0 16px; height: 36px;
  background: #1a2a3a; border-bottom: 1px solid #2a3a4a;
  font-size: 12px;
}
.header-title { font-weight: 600; color: #4fc3f7; white-space: nowrap; }
.event-stream { flex: 1; display: flex; gap: 16px; overflow-x: auto; }
.event-item { white-space: nowrap; display: flex; gap: 6px; }
.event-time { color: #666; }
.event-level.warning { color: #ff9800; }
.event-level.critical { color: #f44336; }
.event-level.info { color: #4caf50; }
.event-msg { color: #bbb; }
.event-empty { color: #555; }
.connection-badge { padding: 2px 10px; border-radius: 10px; background: #333; color: #999; font-size: 11px; white-space: nowrap; }
.connection-badge.connected { background: #1b5e20; color: #4caf50; }
</style>
