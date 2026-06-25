<template>
  <div class="event-log">
    <h3>事件日志 / Event Log</h3>
    <div class="log-lines" ref="logContainer">
      <div v-if="events.length === 0" class="log-empty">暂无事件 / No events recorded</div>
      <div v-for="(ev, i) in sortedEvents" :key="i" class="log-line" :class="'level-' + ev.level">
        <span class="log-time">{{ formatTime(ev.timestamp) }}</span>
        <span class="log-msg">{{ ev.message }}</span>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch, nextTick } from 'vue'
import type { AlertEvent } from '../types/ups'

const props = defineProps<{ events: AlertEvent[] }>()
const logContainer = ref<HTMLDivElement>()

const sortedEvents = computed(() => {
  return [...props.events].sort((a, b) => new Date(b.timestamp).getTime() - new Date(a.timestamp).getTime())
})

watch(() => props.events?.length, async () => {
  await nextTick()
  if (logContainer.value) {
    logContainer.value.scrollTop = 0
  }
})

function formatTime(ts: string): string {
  if (!ts) return ''
  const d = new Date(ts)
  const y = d.getFullYear()
  const mo = String(d.getMonth() + 1).padStart(2, '0')
  const dd = String(d.getDate()).padStart(2, '0')
  const h = String(d.getHours()).padStart(2, '0')
  const mi = String(d.getMinutes()).padStart(2, '0')
  const s = String(d.getSeconds()).padStart(2, '0')
  return `${y}/${mo}/${dd} ${h}:${mi}:${s}`
}
</script>

<style scoped>
.event-log {
  background: #FFFFFF;
  border: 1px solid #E0E0E0;
  border-radius: 8px;
  padding: 12px 16px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
}
.event-log h3 {
  font-size: 11px;
  color: #757575;
  letter-spacing: 0.5px;
  margin-bottom: 8px;
}
.log-lines {
  max-height: 100px;
  overflow-y: auto;
  font-family: 'Consolas', 'Courier New', monospace;
  font-size: 11px;
  line-height: 1.7;
}
.log-lines::-webkit-scrollbar { width: 4px; }
.log-lines::-webkit-scrollbar-track { background: #F5F5F5; }
.log-lines::-webkit-scrollbar-thumb { background: #E0E0E0; border-radius: 2px; }
.log-empty {
  color: #BDBDBD;
  text-align: center;
  padding: 12px;
}
.log-line { padding: 1px 0; }
.log-time { color: #BDBDBD; margin-right: 12px; }
.log-msg { color: #616161; }
.log-line.level-critical .log-msg { color: #E53935; font-weight: 500; }
.log-line.level-warning .log-msg { color: #FB8C00; }
.log-line.level-info .log-msg { color: #43A047; }
</style>
