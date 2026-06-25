<template>
  <div class="topology">
    <h3>Power Topology</h3>
    <svg viewBox="0 0 320 260" class="topo-svg">
      <!-- Grid (AC source) -->
      <rect x="20" y="30" width="60" height="40" rx="4" fill="#1a3a1a" stroke="#4caf50" stroke-width="1.5" />
      <text x="50" y="55" text-anchor="middle" fill="#4caf50" font-size="10">Grid</text>

      <!-- Inverter -->
      <rect x="220" y="100" width="70" height="40" rx="4" fill="#1a2a3a" stroke="#4fc3f7" stroke-width="1.5" />
      <text x="255" y="125" text-anchor="middle" fill="#4fc3f7" font-size="10">Inverter</text>

      <!-- Battery -->
      <rect x="20" y="160" width="60" height="40" rx="4" fill="#1a2a1a" stroke="#ff9800" stroke-width="1.5" />
      <text x="50" y="185" text-anchor="middle" fill="#ff9800" font-size="10">Battery</text>

      <!-- Bypass -->
      <rect x="130" y="30" width="60" height="40" rx="4" fill="#1a1a3a" stroke="#2196f3" stroke-width="1.5" />
      <text x="160" y="55" text-anchor="middle" fill="#2196f3" font-size="10">Bypass</text>

      <!-- Output (Load) -->
      <rect x="200" y="200" width="100" height="40" rx="4" fill="#1a1a1a" stroke="#888" stroke-width="1.5" />
      <text x="250" y="225" text-anchor="middle" fill="#888" font-size="10">Output (Load)</text>

      <!-- Paths with animated dots -->
      <!-- Grid -> Inverter -->
      <path d="M80 50 Q150 30 220 120" :stroke="gridToInvColor" stroke-width="2" fill="none" />
      <circle v-if="mode === 'ac'" r="4" :fill="gridToInvColor">
        <animateMotion dur="1.5s" repeatCount="indefinite" path="M80 50 Q150 30 220 120" />
      </circle>

      <!-- Grid -> Bypass -->
      <path d="M80 50 L130 50" :stroke="gridToBypColor" stroke-width="2" fill="none" />
      <circle v-if="mode === 'bypass'" r="4" :fill="gridToBypColor">
        <animateMotion dur="1s" repeatCount="indefinite" path="M80 50 L130 50" />
      </circle>

      <!-- Battery -> Inverter -->
      <path d="M50 160 Q80 130 180 140 L220 120" :stroke="battToInvColor" stroke-width="2" fill="none" />
      <circle v-if="mode === 'battery'" r="4" :fill="battToInvColor">
        <animateMotion dur="2s" repeatCount="indefinite" path="M50 160 Q80 130 180 140 L220 120" />
      </circle>

      <!-- Inverter -> Output -->
      <path d="M255 140 L255 200" stroke="#888" stroke-width="2" fill="none" />
      <circle r="3" fill="#888">
        <animateMotion dur="1s" repeatCount="indefinite" path="M255 140 L255 200" />
      </circle>

      <!-- Bypass -> Output -->
      <path d="M160 70 L160 200 Q160 220 200 220" :stroke="bypToOutColor" stroke-width="2" fill="none" stroke-dasharray="6 3" />

      <!-- Legend -->
      <text x="30" y="250" font-size="10" fill="#667788">Mode: {{ modeLabel }}</text>
    </svg>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { UPSStatus } from '../types/ups'

const props = defineProps<{ status: UPSStatus | null }>()

const mode = computed(() => {
  if (!props.status) return 'offline'
  if (props.status.bypassActive) return 'bypass'
  if (props.status.utilityFail || props.status.batteryStatus === 2) return 'battery'
  return 'ac'
})

const modeLabel = computed(() => {
  return { offline: 'No Data', ac: 'AC Mode (Normal)', battery: 'Battery Mode', bypass: 'Bypass Mode' }[mode.value]
})

const gridToInvColor = computed(() => mode.value === 'ac' ? '#4caf50' : '#333')
const gridToBypColor = computed(() => mode.value === 'bypass' ? '#2196f3' : '#333')
const battToInvColor = computed(() => mode.value === 'battery' ? '#ff9800' : '#333')
const bypToOutColor = computed(() => mode.value === 'bypass' ? '#2196f3' : '#333')
</script>

<style scoped>
.topology {
  padding: 16px; background: #1a2a3a;
  border: 1px solid #2a3a4a; border-radius: 8px;
}
.topology h3 { font-size: 13px; color: #667788; margin-bottom: 12px; }
.topo-svg { width: 100%; }
</style>
