<template>
  <header class="top-header">
    <div class="header-title">UPS Monitor</div>
    <div class="connection-badge" :class="{ connected }">
      <span class="status-dot" :class="{ pulse: connected }"></span>
      <span class="status-text">{{ connectionText }}</span>
    </div>
  </header>
</template>

<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ connected: boolean; portName?: string; protocolType?: string }>()

const connectionText = computed(() => {
  if (!props.connected) return 'Disconnected'
  const proto = props.protocolType ? ` [${props.protocolType}]` : ''
  return `${props.portName || 'Connected'}${proto}`
})
</script>

<style scoped>
.top-header {
  display: flex; align-items: center; justify-content: space-between;
  padding: 0 16px; height: 40px;
  background: #FFFFFF; border-bottom: 1px solid #E0E0E0;
  font-size: 12px;
  box-shadow: 0 1px 2px rgba(0,0,0,0.06);
}
.header-title { font-weight: 700; color: #1565C0; white-space: nowrap; font-size: 14px; letter-spacing: 0.3px; }
.connection-badge {
  display: inline-flex; align-items: center; gap: 6px;
  padding: 3px 10px; border-radius: 10px;
  background: #F5F5F5; color: #9E9E9E;
  font-size: 11px; white-space: nowrap;
}
.connection-badge.connected { background: #E8F5E9; color: #2E7D32; }
.status-dot {
  width: 7px; height: 7px; border-radius: 50%;
  background: #BDBDBD;
}
.connection-badge.connected .status-dot { background: #43A047; }
.status-dot.pulse {
  box-shadow: 0 0 0 0 rgba(67, 160, 71, 0.5);
  animation: pulse-dot 1.8s infinite;
}
@keyframes pulse-dot {
  0% { box-shadow: 0 0 0 0 rgba(67, 160, 71, 0.5); }
  70% { box-shadow: 0 0 0 6px rgba(67, 160, 71, 0); }
  100% { box-shadow: 0 0 0 0 rgba(67, 160, 71, 0); }
}
.status-text { font-weight: 600; }
</style>
