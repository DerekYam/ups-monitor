<template>
  <div class="topology">
    <svg xmlns="http://www.w3.org/2000/svg" :viewBox="`0 0 ${svgW} ${svgH}`" class="topo-svg">
      <defs>
        <!-- Dot-grid background pattern -->
        <pattern id="dot-grid" x="0" y="0" width="24" height="24" patternUnits="userSpaceOnUse">
          <circle cx="1.5" cy="1.5" r="0.5" fill="#dce3ed" />
        </pattern>
        <!-- Load meter gradient -->
        <linearGradient id="load-grad" x1="0%" y1="100%" x2="0%" y2="0%">
          <stop offset="0%" stop-color="#059669" />
          <stop offset="45%" stop-color="#059669" />
          <stop offset="70%" stop-color="#d97706" />
          <stop offset="90%" stop-color="#ea580c" />
          <stop offset="100%" stop-color="#dc2626" />
        </linearGradient>
        <!-- Arrow markers -->
        <marker id="arr-ac" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="3.5" markerHeight="3.5" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 Z" fill="#2563eb" />
        </marker>
        <marker id="arr-dc" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="3.5" markerHeight="3.5" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 Z" fill="#059669" />
        </marker>
        <marker id="arr-bypass" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="3.5" markerHeight="3.5" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 Z" fill="#7c3aed" />
        </marker>
        <marker id="arr-off" viewBox="0 0 10 10" refX="8" refY="5" markerWidth="3.5" markerHeight="3.5" orient="auto">
          <path d="M 0 0 L 10 5 L 0 10 Z" fill="#cbd5e1" />
        </marker>
        <filter id="shadow">
          <feDropShadow dx="0" dy="1" stdDeviation="2" flood-color="#0f172a" flood-opacity="0.06"/>
        </filter>
      </defs>

      <!-- Background -->
      <rect x="0" y="0" :width="svgW" :height="svgH" fill="#f4f7fb" rx="12" />
      <rect x="0" y="0" :width="svgW" :height="svgH" fill="url(#dot-grid)" rx="12" />

      <!-- ============================================= -->
      <!-- TOP STATUS CHIPS (meter-card style)           -->
      <!-- ============================================= -->
      <!-- Topology elements centered as a group -->
      <g transform="translate(75, 0)">
      <g font-family="'Consolas','Courier New',monospace">
        <!-- Chip 1: Voltage Rating -->
        <rect x="20" y="14" width="300" height="46" rx="6" fill="#fff" stroke="#dce3ed" stroke-width="1" filter="url(#shadow)"/>
        <text x="170" y="27" text-anchor="middle" font-size="10" fill="#616161" font-weight="500" font-family="'Segoe UI','Roboto',sans-serif">VOLTAGE RATING</text>
        <text x="170" y="47" text-anchor="middle" font-size="19" fill="#1565C0" font-weight="700">{{ fmtRated(status?.ratedVoltage) }}<tspan font-size="11" fill="#9E9E9E"> Vac</tspan></text>

        <!-- Chip 2: Frequency Rating -->
        <rect x="350" y="14" width="300" height="46" rx="6" fill="#fff" stroke="#dce3ed" stroke-width="1" filter="url(#shadow)"/>
        <text x="500" y="27" text-anchor="middle" font-size="10" fill="#616161" font-weight="500" font-family="'Segoe UI','Roboto',sans-serif">FREQUENCY RATING</text>
        <text x="500" y="47" text-anchor="middle" font-size="19" fill="#1565C0" font-weight="700">{{ fmtRated(status?.ratedFrequency) }}<tspan font-size="11" fill="#9E9E9E"> Hz</tspan></text>

        <!-- Chip 3: Battery Voltage -->
        <rect x="680" y="14" width="300" height="46" rx="6" fill="#fff" stroke="#dce3ed" stroke-width="1" filter="url(#shadow)"/>
        <text x="830" y="27" text-anchor="middle" font-size="10" fill="#616161" font-weight="500" font-family="'Segoe UI','Roboto',sans-serif">BATTERY VOLTAGE</text>
        <text x="830" y="47" text-anchor="middle" font-size="19" fill="#059669" font-weight="700">{{ fmtRated(status?.ratedBattVoltage) }}<tspan font-size="11" fill="#9E9E9E"> Vdc</tspan></text>
      </g>

      <!-- ============================================= -->
      <!-- BYPASS (overhead right-angle route)           -->
      <!-- ============================================= -->
      <g font-family="'Fira Code','SF Mono',monospace">
        <path d="M 65 115 L 65 78 L 815 78 L 815 115"
          fill="none"
          :stroke="isBypass ? '#7c3aed' : '#cbd5e1'"
          :stroke-dasharray="isBypass ? 'none' : '4 4'"
          stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
          :marker-end="isBypass ? 'url(#arr-bypass)' : 'url(#arr-off)'" />
        <circle cx="65" cy="78" r="3" :fill="isBypass ? '#7c3aed' : '#cbd5e1'" />
        <circle cx="815" cy="78" r="3" :fill="isBypass ? '#7c3aed' : '#cbd5e1'" />
        <rect x="370" y="70" width="54" height="16" rx="3" :fill="isBypass ? '#7c3aed' : '#eef2f6'"
          :stroke="isBypass ? '#7c3aed' : '#dce3ed'" stroke-width="0.5" />
        <text x="397" y="81" text-anchor="middle" font-size="8" font-weight="700"
          :fill="isBypass ? '#ffffff' : '#94a3b8'">BYPASS</text>
        <g v-if="isBypass">
          <circle r="2" fill="#a78bfa">
            <animateMotion dur="1s" repeatCount="indefinite" path="M 65 78 L 815 78" />
          </circle>
          <circle r="1.4" fill="#c4b5fd">
            <animateMotion dur="1s" repeatCount="indefinite" begin="0.35s" path="M 65 78 L 815 78" />
          </circle>
        </g>
      </g>

      <!-- ============================================= -->
      <!-- POWER FLOW CABLES                             -->
      <!-- ============================================= -->

      <!-- 1) AC In → Rectifier -->
      <g>
        <line x1="105" y1="145" x2="195" y2="145"
          :stroke="isActive && !isBattery ? '#2563eb' : '#cbd5e1'"
          :stroke-dasharray="isActive && !isBattery ? 'none' : '4 4'"
          stroke-width="2.5" stroke-linecap="round"
          :marker-end="isActive && !isBattery ? 'url(#arr-ac)' : 'url(#arr-off)'" />
        <circle cx="105" cy="145" r="3" :fill="isActive && !isBattery ? '#2563eb' : '#cbd5e1'" />
        <circle cx="195" cy="145" r="3" :fill="isActive && !isBattery ? '#2563eb' : '#cbd5e1'" />
      </g>

      <!-- 2) Rectifier → Inverter -->
      <g>
        <line x1="335" y1="145" x2="490" y2="145"
          :stroke="showDcBus ? '#2563eb' : '#cbd5e1'"
          :stroke-dasharray="showDcBus ? 'none' : '4 4'"
          stroke-width="2.5" stroke-linecap="round"
          :marker-end="showDcBus ? 'url(#arr-ac)' : 'url(#arr-off)'" />
        <circle cx="335" cy="145" r="3" :fill="showDcBus ? '#2563eb' : '#cbd5e1'" />
        <circle cx="490" cy="145" r="3" :fill="showDcBus ? '#2563eb' : '#cbd5e1'" />
      </g>

      <!-- 3) Inverter → AC Out -->
      <g>
        <line x1="630" y1="145" x2="765" y2="145"
          :stroke="showOutputCable ? '#2563eb' : '#cbd5e1'"
          :stroke-dasharray="showOutputCable ? 'none' : '4 4'"
          stroke-width="2.5" stroke-linecap="round"
          :marker-end="showOutputCable ? 'url(#arr-ac)' : 'url(#arr-off)'" />
        <circle cx="630" cy="145" r="3" :fill="showOutputCable ? '#2563eb' : '#cbd5e1'" />
        <circle cx="765" cy="145" r="3" :fill="showOutputCable ? '#2563eb' : '#cbd5e1'" />
      </g>

      <!-- 4) AC Out → Load Meter (right-angle down) -->
      <g>
        <path d="M 805 175 L 805 290"
          fill="none"
          :stroke="showOutputCable ? '#2563eb' : '#cbd5e1'"
          :stroke-dasharray="showOutputCable ? 'none' : '4 4'"
          stroke-width="2.5" stroke-linecap="round"
          :marker-end="showOutputCable ? 'url(#arr-ac)' : 'url(#arr-off)'" />
        <circle cx="805" cy="175" r="3" :fill="showOutputCable ? '#2563eb' : '#cbd5e1'" />
        <circle cx="805" cy="290" r="3" :fill="showOutputCable ? '#2563eb' : '#cbd5e1'" />
      </g>

      <!-- 5) Rectifier → Battery (charging, Z-route) -->
      <g>
        <path d="M 265 185 L 265 270 L 440 270 L 440 310"
          fill="none"
          :stroke="showChargeCable ? '#059669' : '#cbd5e1'"
          :stroke-dasharray="showChargeCable ? 'none' : '4 4'"
          stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
          :marker-end="showChargeCable ? 'url(#arr-dc)' : 'url(#arr-off)'" />
        <circle cx="265" cy="185" r="3" :fill="showChargeCable ? '#059669' : '#cbd5e1'" />
        <circle cx="265" cy="270" r="2" :fill="showChargeCable ? '#059669' : '#cbd5e1'" />
        <circle cx="440" cy="270" r="2" :fill="showChargeCable ? '#059669' : '#cbd5e1'" />
        <circle cx="440" cy="310" r="3" :fill="showChargeCable ? '#059669' : '#cbd5e1'" />
      </g>

      <!-- 6) Battery → Inverter (discharging, Z-route) -->
      <g>
        <path d="M 440 386 L 440 270 L 560 270 L 560 190"
          fill="none"
          :stroke="isBattery ? '#059669' : '#cbd5e1'"
          :stroke-dasharray="isBattery ? 'none' : '4 4'"
          stroke-width="2" stroke-linecap="round" stroke-linejoin="round"
          :marker-end="isBattery ? 'url(#arr-dc)' : 'url(#arr-off)'" />
        <circle cx="440" cy="386" r="3" :fill="isBattery ? '#059669' : '#cbd5e1'" />
        <circle cx="440" cy="270" r="2" :fill="isBattery ? '#059669' : '#cbd5e1'" />
        <circle cx="560" cy="270" r="2" :fill="isBattery ? '#059669' : '#cbd5e1'" />
        <circle cx="560" cy="190" r="3" :fill="isBattery ? '#059669' : '#cbd5e1'" />
      </g>

      <!-- ============================================= -->
      <!-- ANIMATED FLOW PARTICLES                       -->
      <!-- ============================================= -->

      <g v-if="isActive && !isBattery">
        <circle r="2" fill="#93c5fd">
          <animateMotion dur="0.9s" repeatCount="indefinite" path="M 108 145 L 192 145" />
        </circle>
        <circle r="1.4" fill="#bfdbfe">
          <animateMotion dur="0.9s" repeatCount="indefinite" begin="0.3s" path="M 108 145 L 192 145" />
        </circle>
      </g>

      <g v-if="showDcBus">
        <circle r="2" fill="#93c5fd">
          <animateMotion dur="0.9s" repeatCount="indefinite" path="M 338 145 L 487 145" />
        </circle>
        <circle r="1.4" fill="#bfdbfe">
          <animateMotion dur="0.9s" repeatCount="indefinite" begin="0.3s" path="M 338 145 L 487 145" />
        </circle>
      </g>

      <g v-if="showOutputCable">
        <circle r="2" fill="#93c5fd">
          <animateMotion dur="0.9s" repeatCount="indefinite" path="M 633 145 L 762 145" />
        </circle>
        <circle r="1.4" fill="#bfdbfe">
          <animateMotion dur="0.9s" repeatCount="indefinite" begin="0.3s" path="M 633 145 L 762 145" />
        </circle>
      </g>

      <g v-if="showOutputCable">
        <circle r="2" fill="#93c5fd">
          <animateMotion dur="1s" repeatCount="indefinite" path="M 805 180 L 805 287" />
        </circle>
        <circle r="1.4" fill="#bfdbfe">
          <animateMotion dur="1s" repeatCount="indefinite" begin="0.35s" path="M 805 180 L 805 287" />
        </circle>
      </g>

      <g v-if="showChargeCable">
        <circle r="2" fill="#6ee7b7">
          <animateMotion dur="1.2s" repeatCount="indefinite"
            path="M 265 190 L 265 270 L 440 270 L 440 307" />
        </circle>
        <circle r="1.4" fill="#a7f3d0">
          <animateMotion dur="1.2s" repeatCount="indefinite" begin="0.4s"
            path="M 265 190 L 265 270 L 440 270 L 440 307" />
        </circle>
      </g>

      <g v-if="isBattery">
        <circle r="2" fill="#6ee7b7">
          <animateMotion dur="1.2s" repeatCount="indefinite"
            path="M 440 383 L 440 270 L 560 270 L 560 193" />
        </circle>
        <circle r="1.4" fill="#a7f3d0">
          <animateMotion dur="1.2s" repeatCount="indefinite" begin="0.4s"
            path="M 440 383 L 440 270 L 560 270 L 560 193" />
        </circle>
      </g>

      <!-- ============================================= -->
      <!-- COMPONENT BLOCKS                              -->
      <!-- ============================================= -->

      <!-- ---- AC INPUT ---- -->
      <g font-family="'Fira Code','SF Mono',monospace">
        <rect x="25" y="115" width="80" height="60" rx="7" fill="#ffffff"
          :stroke="isActive ? '#2563eb' : '#dce3ed'" stroke-width="1.5" filter="url(#shadow)" />
        <rect x="25" y="115" width="80" height="3" rx="1.5" :fill="isActive ? '#2563eb' : '#dce3ed'" />
        <g :stroke="isActive ? '#2563eb' : '#cbd5e1'" fill="none" stroke-width="1.5" stroke-linecap="round">
          <path d="M 45 143 Q 50 136 55 143 Q 60 150 65 143" />
          <line x1="40" y1="150" x2="70" y2="150" stroke-width="0.5" opacity="0.3" />
        </g>
        <text x="65" y="168" text-anchor="middle" font-size="8" font-weight="700"
          :fill="isActive ? '#2563eb' : '#94a3b8'">AC INPUT</text>
      </g>

      <!-- ---- RECTIFIER ---- -->
      <g font-family="'Fira Code','SF Mono',monospace">
        <rect x="195" y="105" width="140" height="80" rx="7" fill="#ffffff"
          :stroke="showDcBus ? '#d97706' : '#dce3ed'" stroke-width="1.5" filter="url(#shadow)" />
        <rect x="195" y="105" width="140" height="3" rx="1.5" :fill="showDcBus ? '#d97706' : '#dce3ed'" />
        <text x="265" y="120" text-anchor="middle" font-size="8" font-weight="700"
          :fill="showDcBus ? '#d97706' : '#94a3b8'">RECTIFIER</text>
        <text x="265" y="127" text-anchor="middle" font-size="6"
          :fill="showDcBus ? '#92400e' : '#cbd5e1'">AC → DC</text>
        <g :stroke="showDcBus ? '#d97706' : '#cbd5e1'" fill="none" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round">
          <path d="M 215 153 Q 219 147 223 153 Q 227 159 231 153" />
          <polygon points="240,138 260,153 240,168"
            :fill="showDcBus ? 'rgba(217,119,6,0.08)' : 'transparent'"
            :stroke="showDcBus ? '#d97706' : '#cbd5e1'" />
          <line x1="260" y1="138" x2="260" y2="168" />
          <line x1="270" y1="144" x2="298" y2="144" />
          <line x1="270" y1="162" x2="298" y2="162" />
          <text x="303" y="148" font-size="7" :fill="showDcBus ? '#059669' : '#94a3b8'" stroke="none" font-weight="700">+</text>
          <text x="303" y="166" font-size="7" :fill="showDcBus ? '#94a3b8' : '#cbd5e1'" stroke="none">−</text>
        </g>
      </g>

      <!-- ---- INVERTER ---- -->
      <g font-family="'Fira Code','SF Mono',monospace">
        <rect x="490" y="105" width="140" height="80" rx="7" fill="#ffffff"
          :stroke="showOutputCable ? '#059669' : '#dce3ed'" stroke-width="1.5" filter="url(#shadow)" />
        <rect x="490" y="105" width="140" height="3" rx="1.5" :fill="showOutputCable ? '#059669' : '#dce3ed'" />
        <text x="560" y="120" text-anchor="middle" font-size="8" font-weight="700"
          :fill="showOutputCable ? '#059669' : '#94a3b8'">INVERTER</text>
        <text x="560" y="127" text-anchor="middle" font-size="6"
          :fill="showOutputCable ? '#065f46' : '#cbd5e1'">DC → AC</text>
        <g :stroke="isActive ? '#059669' : '#cbd5e1'" fill="none" stroke-width="1.2" stroke-linecap="round" stroke-linejoin="round">
          <line x1="510" y1="144" x2="525" y2="144" />
          <line x1="510" y1="162" x2="525" y2="162" />
          <text x="505" y="148" font-size="7" :fill="isActive ? '#059669' : '#94a3b8'" stroke="none" font-weight="700">+</text>
          <text x="505" y="166" font-size="7" :fill="isActive ? '#94a3b8' : '#cbd5e1'" stroke="none">−</text>
          <path d="M 533 138 L 533 153 L 540 153" />
          <path d="M 533 168 L 533 153" />
          <line x1="528" y1="138" x2="538" y2="138" />
          <line x1="528" y1="168" x2="538" y2="168" />
          <path d="M 558 153 Q 567 142 577 153 Q 587 164 596 153" stroke-width="1.5" />
          <line x1="550" y1="153" x2="605" y2="153" stroke-width="0.5" opacity="0.3" />
        </g>
      </g>

      <!-- ---- AC OUTPUT ---- -->
      <g font-family="'Fira Code','SF Mono',monospace">
        <rect x="765" y="115" width="80" height="60" rx="7" fill="#ffffff"
          :stroke="showOutputCable ? '#2563eb' : '#dce3ed'" stroke-width="1.5" filter="url(#shadow)" />
        <rect x="765" y="115" width="80" height="3" rx="1.5" :fill="showOutputCable ? '#2563eb' : '#dce3ed'" />
        <g :stroke="showOutputCable ? '#2563eb' : '#cbd5e1'" fill="none" stroke-width="1.5" stroke-linecap="round">
          <path d="M 785 143 Q 790 136 795 143 Q 800 150 805 143" />
          <line x1="780" y1="150" x2="810" y2="150" stroke-width="0.5" opacity="0.3" />
          <path d="M 815 148 L 820 143 L 815 138" stroke-width="1.2" />
        </g>
        <text x="805" y="168" text-anchor="middle" font-size="8" font-weight="700"
          :fill="showOutputCable ? '#2563eb' : '#94a3b8'">AC OUTPUT</text>
      </g>

      <!-- ---- LOAD METER ---- -->
      <g font-family="'Fira Code','SF Mono',monospace">
        <rect x="765" y="290" width="110" height="170" rx="7" fill="#ffffff"
          :stroke="showOutputCable ? '#2563eb' : '#dce3ed'" stroke-width="1.5" filter="url(#shadow)" />
        <rect x="765" y="290" width="110" height="3" rx="1.5" :fill="showOutputCable ? '#2563eb' : '#dce3ed'" />
        <text x="820" y="308" text-anchor="middle" font-size="8" font-weight="600" fill="#94a3b8">LOAD</text>
        <text x="820" y="342" text-anchor="middle" font-size="30" font-weight="700"
          :fill="showOutputCable ? '#0f172a' : '#94a3b8'"
          v-if="status">{{ Math.round(status.loadPercent) }}<tspan font-size="14" :fill="showOutputCable ? '#94a3b8' : '#cbd5e1'">%</tspan></text>
        <text x="820" y="342" text-anchor="middle" font-size="30" font-weight="700" fill="#cbd5e1" v-else>--%</text>
        <!-- Bar background -->
        <rect x="795" y="358" width="8" height="82" rx="3" fill="#eef2f6" />
        <!-- Bar fill -->
        <rect x="795" :y="440 - barHeight" width="8" :height="barHeight" rx="3"
          :fill="showOutputCable ? 'url(#load-grad)' : '#e2e8f0'"
          :opacity="showOutputCable ? '1' : '0.6'" />
        <g stroke="#dce3ed" stroke-width="0.5">
          <line x1="807" y1="358" x2="813" y2="358" />
          <line x1="807" y1="378" x2="813" y2="378" />
          <line x1="807" y1="398" x2="813" y2="398" />
          <line x1="807" y1="418" x2="813" y2="418" />
          <line x1="807" y1="438" x2="813" y2="438" />
        </g>
        <g font-size="6" fill="#94a3b8">
          <text x="817" y="361">100</text>
          <text x="817" y="381">75</text>
          <text x="817" y="401">50</text>
          <text x="817" y="421">25</text>
          <text x="817" y="441">0</text>
        </g>
      </g>

      <!-- ---- BATTERY ---- -->
      <g font-family="'Fira Code','SF Mono',monospace">
        <rect x="360" y="310" width="160" height="76" rx="7" fill="#ffffff"
          :stroke="battActive ? '#059669' : '#dce3ed'" stroke-width="1.5" filter="url(#shadow)" />
        <rect x="360" y="310" width="160" height="3" rx="1.5" :fill="battActive ? '#059669' : '#dce3ed'" />
        <text x="440" y="330" text-anchor="middle" font-size="8" font-weight="700"
          :fill="battActive ? '#059669' : '#94a3b8'">BATTERY</text>
        <g>
          <rect x="398" y="340" width="52" height="22" rx="4" fill="none"
            :stroke="battActive ? '#059669' : '#cbd5e1'" stroke-width="1.5" />
          <rect x="450" y="346" width="5" height="10" rx="1.5"
            :fill="battActive ? '#059669' : '#cbd5e1'" />
          <rect x="401" y="343" :width="battFill" height="16" rx="2"
            :fill="battColor" />
          <polygon v-if="isChargingVisible"
            points="418,341 412,350 420,350 415,359"
            fill="#ffffff" />
        </g>
        <text x="440" y="378" text-anchor="middle" font-size="9" font-weight="700"
          :fill="battActive ? '#0f172a' : '#94a3b8'"
          v-if="status">{{ Math.round(status.capacity) }}%</text>
        <text x="440" y="378" text-anchor="middle" font-size="9" font-weight="700" fill="#cbd5e1" v-else>--%</text>
      </g>
      </g>

      <!-- ============================================= -->
      <!-- MODE INDICATOR BAR                            -->
      <!-- ============================================= -->
      <g font-family="'Fira Code','SF Mono',monospace">
        <rect x="20" y="510" width="1110" height="26" rx="7" fill="#ffffff"
          :stroke="mode !== 'offline' ? modeLabelColor + '44' : '#dce3ed'" stroke-width="1" filter="url(#shadow)" />
        <circle cx="40" cy="523" r="4" :fill="modeLabelColor" />
        <circle cx="40" cy="523" r="7" :fill="modeLabelColor" opacity="0.2" />
        <text x="56" y="526" :fill="modeLabelColor" font-size="10" font-weight="600">{{ modeLabel }}</text>
      </g>
    </svg>
  </div>
</template>

<script setup lang="ts">
import { computed } from 'vue'
import type { UPSStatus } from '../types/ups'

const props = defineProps<{ status: UPSStatus | null }>()

const svgW = 1150
const svgH = 565

type RunMode = 'ac' | 'battery' | 'bypass' | 'offline'

const mode = computed<RunMode>(() => {
  if (!props.status) return 'offline'
  if (props.status.bypassActive) return 'bypass'
  if (props.status.utilityFail || props.status.batteryStatus === 2) return 'battery'
  return 'ac'
})

const isBypass = computed(() => mode.value === 'bypass')
const isBattery = computed(() => mode.value === 'battery')
const isAc = computed(() => mode.value === 'ac')
const isActive = computed(() => mode.value !== 'offline')
const battActive = computed(() => props.status && (props.status.batteryStatus === 2 || props.status.utilityFail || props.status.isCharging))

const showAcCable = computed(() => isActive.value && !isBattery.value)
const showChargeCable = computed(() => isActive.value && isAc.value)
const showOutputCable = computed(() => isActive.value)
const showDcBus = computed(() => isAc.value)

const isChargingVisible = computed(() => props.status?.isCharging === true)

const batHeight = 82
const barHeight = computed(() => {
  if (!props.status) return 0
  return Math.min(Math.max(props.status.loadPercent, 0), 100) / 100 * batHeight
})

const battFill = computed(() => {
  if (!props.status) return '0px'
  const maxFill = 48
  return Math.min(Math.max(props.status.capacity, 0), 100) / 100 * maxFill + 'px'
})

const battColor = computed(() => {
  if (!props.status) return '#cbd5e1'
  const cap = props.status.capacity
  if (cap > 50) return '#059669'
  if (cap > 20) return '#d97706'
  return '#dc2626'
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
    ac: '#2563eb',
    battery: '#d97706',
    bypass: '#7c3aed',
    offline: '#94a3b8',
  }
  return colors[mode.value]
})

function fmtRated(v: number | undefined): string {
  return v != null && v > 0 ? v.toFixed(1) : '--'
}
</script>

<style scoped>
.topology {
  background: transparent;
  border-radius: 12px;
  overflow: hidden;
}
.topo-svg {
  width: 100%;
  display: block;
}
</style>
