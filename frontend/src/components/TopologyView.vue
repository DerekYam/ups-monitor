<template>
  <div class="topology">
    <h3>Power Topology</h3>
    <svg viewBox="0 0 420 300" class="topo-svg">
      <defs>
        <!-- Arrow markers -->
        <marker id="arrow-green" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 z" fill="#4caf50" />
        </marker>
        <marker id="arrow-orange" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 z" fill="#ff9800" />
        </marker>
        <marker id="arrow-blue" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 z" fill="#2196f3" />
        </marker>
        <marker id="arrow-gray" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 z" fill="#444" />
        </marker>
        <marker id="arrow-dim-green" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 z" fill="#1a5a1a" />
        </marker>
        <marker id="arrow-dim-orange" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 z" fill="#5a3a00" />
        </marker>
        <marker id="arrow-dim-blue" viewBox="0 0 10 10" refX="9" refY="5" markerWidth="6" markerHeight="6" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 z" fill="#1a2a5a" />
        </marker>

        <!-- Glow filters -->
        <filter id="glow-green" x="-20%" y="-20%" width="140%" height="140%">
          <feGaussianBlur stdDeviation="3" result="blur" />
          <feMerge><feMergeNode in="blur"/><feMergeNode in="SourceGraphic"/></feMerge>
        </filter>
        <filter id="glow-orange" x="-20%" y="-20%" width="140%" height="140%">
          <feGaussianBlur stdDeviation="3" result="blur" />
          <feMerge><feMergeNode in="blur"/><feMergeNode in="SourceGraphic"/></feMerge>
        </filter>
        <filter id="glow-blue" x="-20%" y="-20%" width="140%" height="140%">
          <feGaussianBlur stdDeviation="3" result="blur" />
          <feMerge><feMergeNode in="blur"/><feMergeNode in="SourceGraphic"/></feMerge>
        </filter>

        <!-- Box shadows -->
        <filter id="box-shadow">
          <feDropShadow dx="0" dy="2" stdDeviation="3" flood-color="#000" flood-opacity="0.5" />
        </filter>

        <!-- Grid pattern background for industrial feel -->
        <pattern id="grid-pattern" width="20" height="20" patternUnits="userSpaceOnUse">
          <path d="M 20 0 L 0 0 0 20" fill="none" stroke="#0d1a24" stroke-width="0.5" />
        </pattern>

        <!-- Box gradients -->
        <linearGradient id="grad-grid" x1="0%" y1="0%" x2="0%" y2="100%">
          <stop offset="0%" stop-color="#1a3a1a" />
          <stop offset="100%" stop-color="#0d1f0d" />
        </linearGradient>
        <linearGradient id="grad-bypass" x1="0%" y1="0%" x2="0%" y2="100%">
          <stop offset="0%" stop-color="#1a2a3a" />
          <stop offset="100%" stop-color="#0d1a24" />
        </linearGradient>
        <linearGradient id="grad-battery" x1="0%" y1="0%" x2="0%" y2="100%">
          <stop offset="0%" stop-color="#1a2a1a" />
          <stop offset="100%" stop-color="#0d1f0d" />
        </linearGradient>
        <linearGradient id="grad-inverter" x1="0%" y1="0%" x2="0%" y2="100%">
          <stop offset="0%" stop-color="#1a2a3a" />
          <stop offset="100%" stop-color="#0d1a24" />
        </linearGradient>
        <linearGradient id="grad-output" x1="0%" y1="0%" x2="0%" y2="100%">
          <stop offset="0%" stop-color="#1a1a1a" />
          <stop offset="100%" stop-color="#0d0d0d" />
        </linearGradient>
      </defs>

      <!-- Background -->
      <rect width="420" height="300" fill="url(#grid-pattern)" rx="6" />

      <!-- ===== CONNECTION PATHS ===== -->

      <!-- Grid -> Inverter main path -->
      <path d="M 115 55 Q 180 55 220 55 Q 260 55 260 105" :class="['power-path', gridToInvCls]" fill="none"
        :marker-end="'url(#arrow-' + gridToInvArrow + ')'" />

      <!-- Grid -> Bypass -->
      <path d="M 115 55 L 170 55" :class="['power-path', gridToBypCls]" fill="none"
        :marker-end="'url(#arrow-' + gridToBypArrow + ')'" />

      <!-- Inverter -> Output -->
      <path d="M 290 175 Q 290 220 330 220 Q 370 220 370 250" :class="['power-path', invToOutCls]" fill="none"
        :marker-end="'url(#arrow-' + invToOutArrow + ')'" />

      <!-- Battery -> Inverter -->
      <path d="M 85 190 Q 85 130 180 130 L 260 130" :class="['power-path', battToInvCls]" fill="none"
        :marker-end="'url(#arrow-' + battToInvArrow + ')'" />

      <!-- Bypass -> Output -->
      <path d="M 200 85 L 200 250 Q 200 250 340 250" :class="['power-path', bypToOutCls]" fill="none" stroke-dasharray="6 4"
        :marker-end="'url(#arrow-' + bypToOutArrow + ')'" />

      <!-- ===== ANIMATED ENERGY PARTICLES ===== -->

      <!-- AC mode: Grid -> Inverter particles -->
      <g v-if="mode === 'ac'">
        <circle r="4" fill="#4caf50" filter="url(#glow-green)">
          <animateMotion dur="1.2s" repeatCount="indefinite" path="M 115 55 Q 180 55 220 55 Q 260 55 260 105" />
        </circle>
        <circle r="3" fill="#69f0ae" filter="url(#glow-green)">
          <animateMotion dur="1.2s" repeatCount="indefinite" begin="0.3s" path="M 115 55 Q 180 55 220 55 Q 260 55 260 105" />
        </circle>
        <circle r="3" fill="#4caf50" filter="url(#glow-green)">
          <animateMotion dur="1.2s" repeatCount="indefinite" begin="0.6s" path="M 115 55 Q 180 55 220 55 Q 260 55 260 105" />
        </circle>
        <circle r="2" fill="#a5d6a7" filter="url(#glow-green)">
          <animateMotion dur="1.2s" repeatCount="indefinite" begin="0.9s" path="M 115 55 Q 180 55 220 55 Q 260 55 260 105" />
        </circle>

        <!-- Inverter -> Output particles -->
        <circle r="4" fill="#4caf50" filter="url(#glow-green)">
          <animateMotion dur="1s" repeatCount="indefinite" path="M 290 175 Q 290 220 330 220 Q 370 220 370 250" />
        </circle>
        <circle r="3" fill="#69f0ae" filter="url(#glow-green)">
          <animateMotion dur="1s" repeatCount="indefinite" begin="0.25s" path="M 290 175 Q 290 220 330 220 Q 370 220 370 250" />
        </circle>
        <circle r="3" fill="#4caf50" filter="url(#glow-green)">
          <animateMotion dur="1s" repeatCount="indefinite" begin="0.5s" path="M 290 175 Q 290 220 330 220 Q 370 220 370 250" />
        </circle>
        <circle r="2" fill="#a5d6a7" filter="url(#glow-green)">
          <animateMotion dur="1s" repeatCount="indefinite" begin="0.75s" path="M 290 175 Q 290 220 330 220 Q 370 220 370 250" />
        </circle>
      </g>

      <!-- Battery mode particles -->
      <g v-if="mode === 'battery'">
        <circle r="4" fill="#ff9800" filter="url(#glow-orange)">
          <animateMotion dur="1.5s" repeatCount="indefinite" path="M 85 190 Q 85 130 180 130 L 260 130" />
        </circle>
        <circle r="3" fill="#ffb74d" filter="url(#glow-orange)">
          <animateMotion dur="1.5s" repeatCount="indefinite" begin="0.4s" path="M 85 190 Q 85 130 180 130 L 260 130" />
        </circle>
        <circle r="3" fill="#ff9800" filter="url(#glow-orange)">
          <animateMotion dur="1.5s" repeatCount="indefinite" begin="0.8s" path="M 85 190 Q 85 130 180 130 L 260 130" />
        </circle>

        <circle r="4" fill="#ff9800" filter="url(#glow-orange)">
          <animateMotion dur="1s" repeatCount="indefinite" path="M 290 175 Q 290 220 330 220 Q 370 220 370 250" />
        </circle>
        <circle r="3" fill="#ffb74d" filter="url(#glow-orange)">
          <animateMotion dur="1s" repeatCount="indefinite" begin="0.3s" path="M 290 175 Q 290 220 330 220 Q 370 220 370 250" />
        </circle>
        <circle r="2" fill="#ffe0b2" filter="url(#glow-orange)">
          <animateMotion dur="1s" repeatCount="indefinite" begin="0.6s" path="M 290 175 Q 290 220 330 220 Q 370 220 370 250" />
        </circle>
      </g>

      <!-- Bypass mode particles -->
      <g v-if="mode === 'bypass'">
        <circle r="4" fill="#2196f3" filter="url(#glow-blue)">
          <animateMotion dur="1.2s" repeatCount="indefinite" path="M 115 55 L 170 55" />
        </circle>
        <circle r="3" fill="#64b5f6" filter="url(#glow-blue)">
          <animateMotion dur="1.2s" repeatCount="indefinite" begin="0.4s" path="M 115 55 L 170 55" />
        </circle>
        <circle r="3" fill="#2196f3" filter="url(#glow-blue)">
          <animateMotion dur="1.2s" repeatCount="indefinite" begin="0.8s" path="M 115 55 L 170 55" />
        </circle>

        <circle r="4" fill="#2196f3" filter="url(#glow-blue)">
          <animateMotion dur="1.5s" repeatCount="indefinite" path="M 200 85 L 200 250 Q 200 250 340 250" />
        </circle>
        <circle r="3" fill="#64b5f6" filter="url(#glow-blue)">
          <animateMotion dur="1.5s" repeatCount="indefinite" begin="0.5s" path="M 200 85 L 200 250 Q 200 250 340 250" />
        </circle>
      </g>

      <!-- ===== BOXES ===== -->

      <!-- Grid -->
      <g filter="url(#box-shadow)">
        <rect x="30" y="30" width="86" height="50" rx="6" fill="url(#grad-grid)" stroke="#4caf50" stroke-width="2" />
        <rect x="32" y="32" width="82" height="46" rx="4" fill="none" stroke="rgba(255,255,255,0.05)" />
        <text x="73" y="58" text-anchor="middle" fill="#4caf50" font-size="12" font-weight="bold">Grid</text>
        <text x="73" y="72" text-anchor="middle" :fill="gridActive ? '#4caf50' : '#555'" font-size="8">{{ gridActive ? 'Online' : 'Offline' }}</text>
      </g>

      <!-- Bypass -->
      <g filter="url(#box-shadow)">
        <rect x="170" y="30" width="72" height="50" rx="6" fill="url(#grad-bypass)" stroke="#2196f3" stroke-width="2" />
        <rect x="172" y="32" width="68" height="46" rx="4" fill="none" stroke="rgba(255,255,255,0.05)" />
        <text x="206" y="58" text-anchor="middle" fill="#2196f3" font-size="12" font-weight="bold">Bypass</text>
        <text x="206" y="72" text-anchor="middle" :fill="mode === 'bypass' ? '#2196f3' : '#555'" font-size="8">{{ mode === 'bypass' ? 'Active' : 'Standby' }}</text>
      </g>

      <!-- Battery -->
      <g filter="url(#box-shadow)">
        <rect x="30" y="165" width="86" height="50" rx="6" fill="url(#grad-battery)" stroke="#ff9800" stroke-width="2" />
        <rect x="32" y="167" width="82" height="46" rx="4" fill="none" stroke="rgba(255,255,255,0.05)" />
        <text x="73" y="193" text-anchor="middle" fill="#ff9800" font-size="12" font-weight="bold">Battery</text>
        <text x="73" y="207" text-anchor="middle" :fill="battActive ? '#ff9800' : '#555'" font-size="8">{{ battLabel }}</text>
      </g>

      <!-- Inverter -->
      <g filter="url(#box-shadow)">
        <rect x="230" y="105" width="86" height="50" rx="6" fill="url(#grad-inverter)" stroke="#4fc3f7" stroke-width="2" />
        <rect x="232" y="107" width="82" height="46" rx="4" fill="none" stroke="rgba(255,255,255,0.05)" />
        <text x="273" y="133" text-anchor="middle" fill="#4fc3f7" font-size="12" font-weight="bold">Inverter</text>
        <text x="273" y="147" text-anchor="middle" fill="#4fc3f7" font-size="8">{{ invLabel }}</text>
      </g>

      <!-- Output / Load -->
      <g filter="url(#box-shadow)">
        <rect x="330" y="225" width="76" height="50" rx="6" fill="url(#grad-output)" stroke="#b0bec5" stroke-width="2" />
        <rect x="332" y="227" width="72" height="46" rx="4" fill="none" stroke="rgba(255,255,255,0.05)" />
        <text x="368" y="253" text-anchor="middle" fill="#b0bec5" font-size="12" font-weight="bold">Output</text>
        <text x="368" y="267" text-anchor="middle" fill="#b0bec5" font-size="8">Load</text>
      </g>

      <!-- Mode indicator -->
      <rect x="10" y="280" width="400" height="16" rx="3" fill="rgba(0,0,0,0.3)" />
      <text x="210" y="292" text-anchor="middle" :fill="modeLabelColor" font-size="10" font-weight="bold">{{ modeLabel }}</text>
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

const gridActive = computed(() => props.status && !props.status.utilityFail)
const battActive = computed(() => props.status && (props.status.batteryStatus === 2 || props.status.utilityFail))

const battLabel = computed(() => {
  if (!props.status) return 'Standby'
  if (props.status.batteryStatus === 2) return 'Discharging'
  if (props.status.isCharging) return 'Charging'
  return 'Idle'
})

const invLabel = computed(() => {
  if (!props.status) return 'Standby'
  if (mode.value === 'ac') return 'Converting'
  if (mode.value === 'battery') return 'Inverting'
  if (mode.value === 'bypass') return 'Idle'
  return 'Standby'
})

const modeLabel = computed(() => {
  const labels: Record<string, string> = {
    ac: 'Active Mode: Grid-tied Double-Conversion',
    battery: 'Active Mode: Battery Discharging',
    bypass: 'Active Mode: Bypass Operation',
    offline: 'Status: Offline — No Data',
  }
  return labels[mode.value]
})

const modeLabelColor = computed(() => {
  const colors: Record<string, string> = {
    ac: '#4caf50',
    battery: '#ff9800',
    bypass: '#2196f3',
    offline: '#666',
  }
  return colors[mode.value]
})

// Path CSS classes
const gridToInvCls = computed(() => mode.value === 'ac' ? 'path-green' : 'path-dim')
const gridToBypCls = computed(() => mode.value === 'bypass' ? 'path-blue' : 'path-dim')
const battToInvCls = computed(() => mode.value === 'battery' ? 'path-orange' : 'path-dim')
const invToOutCls = computed(() => mode.value !== 'offline' ? 'path-green' : 'path-dim')
const bypToOutCls = computed(() => mode.value === 'bypass' ? 'path-blue' : 'path-dim')

// Arrow marker selectors
const gridToInvArrow = computed(() => mode.value === 'ac' ? 'green' : 'dim-green')
const gridToBypArrow = computed(() => mode.value === 'bypass' ? 'blue' : 'dim-blue')
const battToInvArrow = computed(() => mode.value === 'battery' ? 'orange' : 'dim-orange')
const invToOutArrow = computed(() => mode.value !== 'offline' ? 'green' : 'dim-green')
const bypToOutArrow = computed(() => mode.value === 'bypass' ? 'blue' : 'dim-blue')
</script>

<style scoped>
.topology {
  padding: 16px; background: #1a2a3a;
  border: 1px solid #2a3a4a; border-radius: 8px;
  box-shadow: 0 2px 8px rgba(0,0,0,0.3);
}
.topology h3 { font-size: 13px; color: #667788; margin-bottom: 12px; }
.topo-svg { width: 100%; }

/* Path base */
.power-path { stroke-width: 4; stroke-linecap: round; stroke-linejoin: round; transition: stroke 0.5s; }

/* Active path colors */
.path-green { stroke: #4caf50; }
.path-orange { stroke: #ff9800; }
.path-blue { stroke: #2196f3; }
.path-dim { stroke: #1a2a3a; }

/* Gradient definitions via inline style – added via <style> since SVG defs need to be in template */
</style>
