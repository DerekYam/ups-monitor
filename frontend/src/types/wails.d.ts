// Wails runtime type declarations
interface Window {
  go: {
    main: {
      App: {
        Connect(port: string, baud: number): Promise<void>
        ConnectHID(): Promise<void>
        Disconnect(): Promise<void>
        GetAlerts(level: string, page: number, pageSize: number): Promise<api.AlertPage>
        GetDashboard(): Promise<api.DashboardResponse>
        GetHistory(hours: number): Promise<any>
        GetSerialPorts(): Promise<string[]>
      }
    }
  }
}

declare namespace api {
  interface AlertPage {
    alerts: AlertEvent[]
    total: number
    page: number
    pageSize: number
  }

  interface DashboardResponse {
    status: UPSStatus | null
    activeAlerts: AlertEvent[]
    recentEvents: AlertEvent[]
    connected: boolean
    portName: string
  }
}

interface UPSStatus {
  timestamp: string
  inputVoltage: number
  outputVoltage: number
  outputPower: number
  loadPercent: number
  inputFreq: number
  batteryVoltage: number
  temperature: number
  capacity: number
  utilityFail: boolean
  batteryLow: boolean
  bypassActive: boolean
  upsFailed: boolean
  testInProgress: boolean
  shutdownActive: boolean
  beeperOn: boolean
  lineStatus: number
  batteryStatus: number
  isCharging: boolean
  manufacturer: string
  model: string
  version: string
  ratedVoltage: number
  ratedFrequency: number
  ratedBattVoltage: number
  ratedCurrent: number
  ratedPowerVA: number
}

interface AlertEvent {
  id: number
  timestamp: string
  level: 'info' | 'warning' | 'critical'
  code: string
  message: string
  resolved: boolean
}
