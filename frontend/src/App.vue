<template>
  <div class="app-shell">
    <TopHeader :connected="connected" :portName="portName" :protocolType="protocolType" />
    <div class="app-body">
      <SidebarMenu />
      <main class="app-content">
        <router-view
          :status="status"
          :activeAlerts="activeAlerts"
          :recentEvents="recentEvents"
          :connected="connected"
          :portName="portName"
          :protocolType="protocolType"
          :autoDetected="autoDetected"
        />
      </main>
    </div>
  </div>
</template>

<script setup lang="ts">
import { onMounted, onUnmounted } from 'vue'
import TopHeader from './components/TopHeader.vue'
import SidebarMenu from './components/SidebarMenu.vue'
import { useUPSData } from './composables/useUPSData'

const {
  status, activeAlerts, recentEvents, connected, portName, protocolType, autoDetected,
  startPolling, stopPolling, autoDetect,
} = useUPSData()

onMounted(() => {
  autoDetect()
  startPolling()
})
onUnmounted(() => stopPolling())
</script>

<style>
* { margin: 0; padding: 0; box-sizing: border-box; }
body { font-family: 'Segoe UI', 'Roboto', sans-serif; background: #F5F5F5; color: #424242; }
.app-shell { display: flex; flex-direction: column; height: 100vh; }
.app-body { display: flex; flex: 1; overflow: hidden; }
.app-content { flex: 1; overflow-y: auto; padding: 12px; }
</style>
