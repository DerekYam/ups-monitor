import { ref } from 'vue'
import type { UPSStatus, AlertEvent } from '../types/ups'

export function useUPSData() {
  const status = ref<UPSStatus | null>(null)
  const activeAlerts = ref<AlertEvent[]>([])
  const recentEvents = ref<AlertEvent[]>([])
  const connected = ref(false)
  const portName = ref('')
  const protocolType = ref('')
  const autoDetected = ref(false)
  let timer: ReturnType<typeof setInterval> | null = null

  function startPolling() {
    if (timer) return
    timer = setInterval(fetchDashboard, 3000)
    fetchDashboard()
  }

  function stopPolling() {
    if (timer) { clearInterval(timer); timer = null }
  }

  async function fetchDashboard() {
    try {
      const data = await window.go.main.App.GetDashboard()
      status.value = (data.status as UPSStatus | null) ?? null
      activeAlerts.value = data.activeAlerts || []
      recentEvents.value = data.recentEvents || []
      connected.value = data.connected
      portName.value = data.portName || ''
      protocolType.value = data.protocolType || ''
      autoDetected.value = data.autoDetected || false
    } catch (e) {
      console.error('GetDashboard error:', e)
    }
  }

  async function autoDetect() {
    try {
      await window.go.main.App.AutoConnect()
      startPolling()
    } catch (e: any) {
      console.error('AutoConnect error:', e)
      // Do not alert: the backend keeps retrying in the background.
    }
  }

  return {
    status, activeAlerts, recentEvents, connected, portName, protocolType, autoDetected,
    startPolling, stopPolling, autoDetect,
  }
}
