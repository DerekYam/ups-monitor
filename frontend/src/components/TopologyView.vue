<template>
  <div class="topology">
    <svg :viewBox="`0 0 ${svgW} ${svgH}`" class="topo-svg">
      <defs>
        <!-- Arrow markers - Material colors -->
        <marker id="arr-green" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="5" markerHeight="5" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 z" fill="#43A047" />
        </marker>
        <marker id="arr-dim" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="5" markerHeight="5" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 z" fill="#E0E0E0" />
        </marker>
        <marker id="arr-orange" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="5" markerHeight="5" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 z" fill="#FB8C00" />
        </marker>
        <marker id="arr-blue" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="5" markerHeight="5" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 z" fill="#1E88E5" />
        </marker>
        <marker id="arr-red" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="5" markerHeight="5" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 z" fill="#E53935" />
        </marker>

        <!-- Material elevation shadow -->
        <filter id="mat-shadow">
          <feDropShadow dx="0" dy="1" stdDeviation="2" flood-color="#000" flood-opacity="0.12" />
        </filter>
        <filter id="mat-shadow-sm">
          <feDropShadow dx="0" dy="1" stdDeviation="1" flood-color="#000" flood-opacity="0.1" />
        </filter>
      </defs>

      <!-- Background -->
      <rect x="0" y="0" :width="svgW" :height="svgH" fill="#FAFAFA" rx="6" />

      <!-- ============================================ -->
      <!-- TOP RATED INFO BAR -->
      <!-- ============================================ -->
      <g font-family="'Segoe UI',Roboto,sans-serif">
        <rect x="12" y="10" width="245" height="34" rx="4" fill="#FFFFFF" filter="url(#mat-shadow-sm)" />
        <text x="20" y="24" font-size="10" fill="#9E9E9E">额定电压 / Rated Voltage</text>
        <text x="20" y="38" font-size="14" fill="#1565C0" font-weight="600">{{ fmtRated(status?.ratedVoltage) }} Vac</text>

        <rect x="270" y="10" width="245" height="34" rx="4" fill="#FFFFFF" filter="url(#mat-shadow-sm)" />
        <text x="278" y="24" font-size="10" fill="#9E9E9E">额定频率 / Rated Frequency</text>
        <text x="278" y="38" font-size="14" fill="#1565C0" font-weight="600">{{ fmtRated(status?.ratedFrequency) }} Hz</text>

        <rect x="528" y="10" width="245" height="34" rx="4" fill="#FFFFFF" filter="url(#mat-shadow-sm)" />
        <text x="536" y="24" font-size="10" fill="#9E9E9E">电池额定电压 / Batt Voltage Rating</text>
        <text x="536" y="38" font-size="14" fill="#1565C0" font-weight="600">{{ fmtRated(status?.ratedBattVoltage) }} Vdc</text>
      </g>

      <!-- ============================================ -->
      <!-- BYPASS OVERHEAD LINE -->
      <!-- ============================================ -->
      <path d="M 55 82 L 55 60 L 501 60 L 501 82" fill="none"
        :class="mode === 'bypass' ? 'path-bypass' : 'path-dim'"
        stroke-dasharray="6 3"
        :marker-end="mode === 'bypass' ? 'url(#arr-blue)' : 'url(#arr-dim)'" />

      <text x="278" y="57" text-anchor="middle" font-size="8" :fill="mode === 'bypass' ? '#1E88E5' : '#E0E0E0'"
        font-family="'Segoe UI',Roboto,sans-serif">BYPASS</text>

      <!-- Bypass particles -->
      <g v-if="mode === 'bypass'">
        <circle r="3" fill="#1E88E5">
          <animateMotion dur="1.5s" repeatCount="indefinite" path="M 55 60 L 501 60" />
        </circle>
        <circle r="2" fill="#64B5F6">
          <animateMotion dur="1.5s" repeatCount="indefinite" begin="0.5s" path="M 55 60 L 501 60" />
        </circle>
      </g>

      <!-- ============================================ -->
      <!-- MAIN CONNECTION PATHS -->
      <!-- ============================================ -->

      <!-- AC In → Rectifier -->
      <path d="M 95 105 L 125 105" fill="none" :class="isActive ? 'path-green' : 'path-dim'"
        :marker-end="isActive ? 'url(#arr-green)' : 'url(#arr-dim)'" />

      <!-- Rectifier → Booster -->
      <path d="M 207 105 L 237 105" fill="none" :class="isActive ? 'path-green' : 'path-dim'"
        :marker-end="isActive ? 'url(#arr-green)' : 'url(#arr-dim)'" />

      <!-- Booster → Buck -->
      <path d="M 319 105 L 349 105" fill="none" :class="isActive ? 'path-green' : 'path-dim'"
        :marker-end="isActive ? 'url(#arr-green)' : 'url(#arr-dim)'" />

      <!-- Buck → AC Out -->
      <path d="M 431 105 L 461 105" fill="none" :class="isActive ? 'path-green' : 'path-dim'"
        :marker-end="isActive ? 'url(#arr-green)' : 'url(#arr-dim)'" />

      <!-- AC Out → Load -->
      <path d="M 501 128 L 501 210 L 616 210 L 616 285" fill="none" :class="isActive ? 'path-green' : 'path-dim'"
        :marker-end="isActive ? 'url(#arr-green)' : 'url(#arr-dim)'" />

      <!-- Battery → Buck -->
      <path d="M 295 260 L 295 200 L 390 200 L 390 130" fill="none"
        :class="mode === 'battery' ? 'path-orange' : 'path-dim'"
        :marker-end="mode === 'battery' ? 'url(#arr-orange)' : 'url(#arr-dim)'" />

      <!-- ============================================ -->
      <!-- ANIMATED PARTICLES (AC MODE) -->
      <!-- ============================================ -->
      <g v-if="isActive && mode !== 'bypass'">
        <circle r="3" fill="#66BB6A">
          <animateMotion dur="1.2s" repeatCount="indefinite" path="M 95 105 L 125 105 L 207 105 L 237 105 L 319 105 L 349 105 L 431 105 L 461 105" />
        </circle>
        <circle r="2" fill="#A5D6A7">
          <animateMotion dur="1.2s" repeatCount="indefinite" begin="0.4s" path="M 95 105 L 125 105 L 207 105 L 237 105 L 319 105 L 349 105 L 431 105 L 461 105" />
        </circle>
        <circle r="2" fill="#81C784">
          <animateMotion dur="1.2s" repeatCount="indefinite" begin="0.8s" path="M 95 105 L 125 105 L 207 105 L 237 105 L 319 105 L 349 105 L 431 105 L 461 105" />
        </circle>

        <circle r="2.5" fill="#66BB6A">
          <animateMotion dur="1.5s" repeatCount="indefinite" path="M 501 128 L 501 210 L 616 210 L 616 285" />
        </circle>
        <circle r="2" fill="#A5D6A7">
          <animateMotion dur="1.5s" repeatCount="indefinite" begin="0.5s" path="M 501 128 L 501 210 L 616 210 L 616 285" />
        </circle>
      </g>

      <!-- ============================================ -->
      <!-- ANIMATED PARTICLES (BATTERY MODE) -->
      <!-- ============================================ -->
      <g v-if="mode === 'battery'">
        <circle r="3" fill="#FB8C00">
          <animateMotion dur="1.8s" repeatCount="indefinite" path="M 295 260 L 295 200 L 390 200 L 390 130" />
        </circle>
        <circle r="2" fill="#FFB74D">
          <animateMotion dur="1.8s" repeatCount="indefinite" begin="0.6s" path="M 295 260 L 295 200 L 390 200 L 390 130" />
        </circle>

        <circle r="2.5" fill="#66BB6A">
          <animateMotion dur="1.2s" repeatCount="indefinite" path="M 431 105 L 461 105" />
        </circle>
        <circle r="2.5" fill="#66BB6A">
          <animateMotion dur="1.5s" repeatCount="indefinite" path="M 501 128 L 501 210 L 616 210 L 616 285" />
        </circle>
        <circle r="2" fill="#A5D6A7">
          <animateMotion dur="1.5s" repeatCount="indefinite" begin="0.5s" path="M 501 128 L 501 210 L 616 210 L 616 285" />
        </circle>
      </g>

      <!-- ============================================ -->
      <!-- COMPONENT BOXES -->
      <!-- ============================================ -->

      <!-- AC In -->
      <g filter="url(#mat-shadow)" font-family="'Segoe UI',Roboto,sans-serif">
        <rect x="15" y="82" width="80" height="46" rx="4" fill="#FFFFFF" stroke="#E53935" stroke-width="1.5" />
        <rect x="15" y="82" width="80" height="3" rx="1.5" fill="#E53935" />
        <!-- Sine wave -->
        <path d="M 22 105 Q 26 98 30 105 Q 34 112 38 105 Q 42 98 46 105" fill="none" stroke="#E53935" stroke-width="1.5" />
        <text x="60" y="109" text-anchor="middle" fill="#E53935" font-size="11" font-weight="600">AC In</text>
      </g>

      <!-- Rectifier -->
      <g filter="url(#mat-shadow)" font-family="'Segoe UI',Roboto,sans-serif">
        <rect x="125" y="80" width="82" height="50" rx="4" fill="#FFFFFF" stroke="#FB8C00" stroke-width="1.5" />
        <rect x="125" y="80" width="82" height="3" rx="1.5" fill="#FB8C00" />
        <!-- Diode bridge icon -->
        <path d="M 137 97 L 143 97 L 143 107 L 137 107 Z" fill="none" stroke="#FB8C00" stroke-width="1.2" />
        <path d="M 143 97 L 143 105 L 148 105" fill="none" stroke="#FB8C00" stroke-width="1.2" />
        <path d="M 143 107 L 143 99 L 148 99" fill="none" stroke="#FB8C00" stroke-width="1.2" />
        <text x="170" y="109" text-anchor="middle" fill="#FB8C00" font-size="9" font-weight="600">RECTIFIER</text>
      </g>

      <!-- Booster -->
      <g filter="url(#mat-shadow)" font-family="'Segoe UI',Roboto,sans-serif">
        <rect x="237" y="80" width="82" height="50" rx="4" fill="#FFFFFF" :stroke="isActive ? '#43A047' : '#E0E0E0'" stroke-width="1.5" />
        <rect x="237" y="80" width="82" height="3" rx="1.5" :fill="isActive ? '#43A047' : '#E0E0E0'" />
        <path d="M 255 105 L 265 93 L 275 105" fill="none" :stroke="isActive ? '#43A047' : '#E0E0E0'" stroke-width="1.5" />
        <path d="M 265 93 L 265 108" fill="none" :stroke="isActive ? '#43A047' : '#E0E0E0'" stroke-width="1.5" />
        <text x="295" y="109" text-anchor="middle" :fill="isActive ? '#43A047' : '#BDBDBD'" font-size="9" font-weight="600">BOOSTER</text>
      </g>

      <!-- Buck -->
      <g filter="url(#mat-shadow)" font-family="'Segoe UI',Roboto,sans-serif">
        <rect x="349" y="80" width="82" height="50" rx="4" fill="#FFFFFF" :stroke="isActive ? '#43A047' : '#E0E0E0'" stroke-width="1.5" />
        <rect x="349" y="80" width="82" height="3" rx="1.5" :fill="isActive ? '#43A047' : '#E0E0E0'" />
        <path d="M 367 93 L 377 105 L 387 93" fill="none" :stroke="isActive ? '#43A047' : '#E0E0E0'" stroke-width="1.5" />
        <path d="M 377 105 L 377 90" fill="none" :stroke="isActive ? '#43A047' : '#E0E0E0'" stroke-width="1.5" />
        <text x="405" y="109" text-anchor="middle" :fill="isActive ? '#43A047' : '#BDBDBD'" font-size="9" font-weight="600">BUCK</text>
      </g>

      <!-- AC Out -->
      <g filter="url(#mat-shadow)" font-family="'Segoe UI',Roboto,sans-serif">
        <rect x="461" y="82" width="80" height="46" rx="4" fill="#FFFFFF" stroke="#43A047" stroke-width="1.5" />
        <rect x="461" y="82" width="80" height="3" rx="1.5" fill="#43A047" />
        <path d="M 468 105 Q 472 98 476 105 Q 480 112 484 105 Q 488 98 492 105" fill="none" stroke="#43A047" stroke-width="1.5" />
        <text x="506" y="109" text-anchor="middle" fill="#43A047" font-size="11" font-weight="600">AC Out</text>
      </g>

      <!-- 3D Battery -->
      <g filter="url(#mat-shadow)" font-family="'Segoe UI',Roboto,sans-serif">
        <rect x="235" y="260" width="120" height="66" rx="4" fill="#FFFFFF" stroke="#FFA000" stroke-width="1.5" />
        <!-- 3D depth right -->
        <path d="M 355 260 L 362 253 L 362 319 L 355 326 Z" fill="#FFF8E1" stroke="#FFA000" stroke-width="0.5" />
        <!-- 3D depth bottom -->
        <path d="M 235 326 L 242 333 L 362 333 L 355 326 Z" fill="#FFF8E1" stroke="#FFA000" stroke-width="0.5" />
        <!-- 3D top face -->
        <path d="M 235 260 L 242 253 L 362 253 L 355 260 Z" fill="#FFF8E1" stroke="#FFA000" stroke-width="0.5" />
        <!-- Accent bar -->
        <rect x="237" y="262" width="116" height="3" rx="1.5" :fill="battActive ? '#FFA000' : '#E0E0E0'" />
        <!-- Battery icon -->
        <rect x="260" y="278" width="28" height="16" rx="3" fill="none" :stroke="battActive ? '#FFA000' : '#E0E0E0'" stroke-width="1.5" />
        <rect x="288" y="282" width="4" height="8" rx="1" :fill="battActive ? '#FFA000' : '#E0E0E0'" />
        <rect x="263" y="281" :width="battFill" height="10" rx="1.5" :fill="battActive ? '#FFA000' : '#E0E0E0'" />
        <text x="310" y="290" fill="#FFA000" font-size="10" font-weight="600">BATTERY</text>
        <text x="310" y="304" :fill="battActive ? '#FFA000' : '#BDBDBD'" font-size="9">{{ battStatusLabel }}</text>
        <!-- Terminals -->
        <rect x="260" y="318" width="10" height="4" rx="1" :fill="battActive ? '#FFA000' : '#E0E0E0'" />
        <rect x="278" y="318" width="10" height="4" rx="1" :fill="battActive ? '#FFA000' : '#E0E0E0'" />
        <rect x="296" y="318" width="10" height="4" rx="1" :fill="battActive ? '#FFA000' : '#E0E0E0'" />
        <rect x="314" y="318" width="10" height="4" rx="1" :fill="battActive ? '#FFA000' : '#E0E0E0'" />
      </g>

      <!-- Load -->
      <g filter="url(#mat-shadow)" font-family="'Segoe UI',Roboto,sans-serif">
        <rect x="580" y="285" width="72" height="46" rx="4" fill="#FFFFFF" :stroke="isActive ? '#1E88E5' : '#E0E0E0'" stroke-width="1.5" />
        <rect x="580" y="285" width="72" height="3" rx="1.5" :fill="isActive ? '#1E88E5' : '#E0E0E0'" />
        <!-- Power plug icon -->
        <path d="M 598 306 L 598 318" :stroke="isActive ? '#1E88E5' : '#E0E0E0'" stroke-width="1.5" />
        <path d="M 606 306 L 606 318" :stroke="isActive ? '#1E88E5' : '#E0E0E0'" stroke-width="1.5" />
        <path d="M 596 306 L 608 306" :stroke="isActive ? '#1E88E5' : '#E0E0E0'" stroke-width="1.5" />
        <rect x="599" y="296" width="6" height="10" rx="2" :fill="isActive ? '#1E88E5' : '#E0E0E0'" />
        <text x="626" y="312" text-anchor="middle" :fill="isActive ? '#1E88E5' : '#BDBDBD'" font-size="11" font-weight="600">LOAD</text>
      </g>

      <!-- ============================================ -->
      <!-- MODE INDICATOR BAR -->
      <!-- ============================================ -->
      <rect x="10" y="375" :width="svgW - 20" height="18" rx="3" fill="#F5F5F5" />
      <text x="395" y="388" text-anchor="middle" :fill="modeLabelColor" font-size="9" font-weight="600"
        font-family="'Segoe UI',Roboto,sans-serif">{{ modeLabel }}</text>
    </svg>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { UPSStatus } from '../types/ups'

const props = defineProps<{ status: UPSStatus | null }>()

const svgW = 790
const svgH = 400

const mode = computed(() => {
  if (!props.status) return 'offline'
  if (props.status.bypassActive) return 'bypass'
  if (props.status.utilityFail || props.status.batteryStatus === 2) return 'battery'
  return 'ac'
})

const isActive = computed(() => mode.value !== 'offline')
const battActive = computed(() => props.status && (props.status.batteryStatus === 2 || props.status.utilityFail))

const battFill = computed(() => {
  if (!props.status) return '0%'
  return Math.round(props.status.capacity / 100 * 20) + 'px'
})

const battStatusLabel = computed(() => {
  if (!props.status) return 'Standby'
  if (props.status.batteryStatus === 2) return 'Discharging'
  if (props.status.isCharging) return 'Charging'
  if (props.status.capacity < 30) return 'Low: ' + Math.round(props.status.capacity) + '%'
  return 'Idle'
})

const modeLabel = computed(() => {
  const labels: Record<string, string> = {
    ac: 'ACTIVE MODE: AC Power — Grid-Tied Operation',
    battery: 'ACTIVE MODE: Battery Discharging',
    bypass: 'ACTIVE MODE: Bypass Operation',
    offline: 'STATUS: Offline — No Data',
  }
  return labels[mode.value]
})

const modeLabelColor = computed(() => {
  const colors: Record<string, string> = {
    ac: '#43A047',
    battery: '#FB8C00',
    bypass: '#1E88E5',
    offline: '#BDBDBD',
  }
  return colors[mode.value]
})

function fmtRated(v: number | undefined): string {
  return v != null && v > 0 ? v.toFixed(1) : '--'
}
</script>

<style scoped>
.topology {
  background: #FAFAFA;
  border: 1px solid #E0E0E0;
  border-radius: 8px;
  padding: 4px;
  box-shadow: 0 1px 3px rgba(0,0,0,0.08);
  overflow: hidden;
}
.topo-svg {
  width: 100%;
  display: block;
}
.power-path {
  stroke-width: 3;
  stroke-linecap: round;
  stroke-linejoin: round;
  transition: stroke 0.5s;
}
.path-green { stroke: #43A047; }
.path-orange { stroke: #FB8C00; }
.path-bypass { stroke: #1E88E5; stroke-width: 2.5; }
.path-dim { stroke: #E0E0E0; stroke-width: 2; }
</style>
