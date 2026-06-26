export interface UPSStatus {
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
  upstype: boolean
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

export interface AlertEvent {
  id: number
  timestamp: string
  level: 'info' | 'warning' | 'critical'
  code: string
  message: string
  resolved: boolean
}

export interface DashboardResponse {
  status: UPSStatus | null
  activeAlerts: AlertEvent[]
  recentEvents: AlertEvent[]
  connected: boolean
  portName: string
  protocolType: string
  autoDetected: boolean
}

export interface AlertPage {
  alerts: AlertEvent[]
  total: number
  page: number
  pageSize: number
}
