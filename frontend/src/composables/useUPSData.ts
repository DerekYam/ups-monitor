import { ref } from 'vue'
import type { UPSStatus, AlertEvent } from '../types/ups'

export function useUPSData() {
  const status = ref<UPSStatus | null>(null)
  const activeAlerts = ref<AlertEvent[]>([])
  const recentEvents = ref<AlertEvent[]>([])
  const connected = ref(false)
  const portName = ref('')
  const ports = ref<string[]>([])
  let timer: ReturnType<typeof setInterval> | null = null

  function startPolling() {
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
      portName.value = data.portName
    } catch (e) {
      console.error('GetDashboard error:', e)
    }
  }

  async function loadPorts() {
    try {
      ports.value = await window.go.main.App.GetSerialPorts()
    } catch (e) {
      console.error('GetSerialPorts error:', e)
    }
  }

  async function connectHID() {
    try {
      await window.go.main.App.ConnectHID()
      startPolling()
    } catch (e: any) {
      console.error('ConnectHID error:', e)
      window.alert('HID 连接失败:\n' + (e?.message || String(e)))
    }
  }

  async function connect(port: string, baud: number) {
    try {
      await window.go.main.App.Connect(port, baud)
      startPolling()
    } catch (e: any) {
      console.error('Connect error:', e)
      window.alert('串口连接失败:\n' + (e?.message || String(e)))
    }
  }

  async function disconnect() {
    stopPolling()
    try {
      await window.go.main.App.Disconnect()
      connected.value = false
    } catch (e) {
      console.error('Disconnect error:', e)
    }
  }

  return { status, activeAlerts, recentEvents, connected, portName, ports, startPolling, stopPolling, connect, connectHID, disconnect, loadPorts }
}
