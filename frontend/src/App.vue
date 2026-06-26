<template>
  <div class="app-shell">
    <TopHeader :events="recentEvents" :connected="connected" :portName="portName" />
    <div class="app-body">
      <SidebarMenu />
      <main class="app-content">
        <router-view
          :status="status"
          :activeAlerts="activeAlerts"
          :recentEvents="recentEvents"
          :connected="connected"
          :portName="portName"
          :ports="ports"
          @connect="onConnect"
          @connect-hid="onConnectHID"
          @disconnect="onDisconnect"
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
  status, activeAlerts, recentEvents, connected, portName, ports,
  startPolling, stopPolling, connect, connectHID, disconnect, loadPorts,
} = useUPSData()

onMounted(() => {
  loadPorts()
  startPolling()
})
onUnmounted(() => stopPolling())

function onConnect(payload: { port: string; baud: number }) {
  connect(payload.port, payload.baud)
}
function onConnectHID() {
  connectHID()
}
function onDisconnect() {
  disconnect()
}
</script>

<style>
* { margin: 0; padding: 0; box-sizing: border-box; }
body { font-family: 'Segoe UI', 'Roboto', sans-serif; background: #F5F5F5; color: #424242; }
.app-shell { display: flex; flex-direction: column; height: 100vh; }
.app-body { display: flex; flex: 1; overflow: hidden; }
.app-content { flex: 1; overflow-y: auto; padding: 16px; }
</style>
