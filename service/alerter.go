package service

import (
	"database/sql"
	"fmt"
	"math"

	"ups-monitor/protocol"
	"ups-monitor/repository"

	"github.com/gen2brain/beeep"
)

type Alerter struct {
	db           *sql.DB
	lastAlertMap map[string]bool // code -> currently active
	lastStatus   *protocol.UPSStatus
	lastAvr      bool
}

func NewAlerter(db *sql.DB) *Alerter {
	return &Alerter{
		db:           db,
		lastAlertMap: make(map[string]bool),
	}
}

// Evaluate is called after every poll. It logs state transitions and raises
// persistent alerts for fault conditions.
func (a *Alerter) Evaluate(s *protocol.UPSStatus, connected bool, consecutiveFails int) {
	if !connected || s == nil {
		if consecutiveFails >= 3 {
			a.raise("critical", "COMM_LOST", "UPS communication lost - 3 consecutive failures")
		}
		return
	}

	// Connection restored
	if a.lastAlertMap["COMM_LOST"] {
		a.clear("COMM_LOST", "UPS communication restored")
	}

	// Detect transitions against previous status
	if a.lastStatus != nil {
		a.detectTransitions(a.lastStatus, s)
	}

	// Persistent fault alerts
	if s.UtilityFail {
		a.raise("warning", "ON_BATTERY", "Utility power lost - running on battery")
	} else {
		if a.lastAlertMap["ON_BATTERY"] {
			a.clear("ON_BATTERY", "Utility power restored")
		}
	}

	if s.BatteryLow {
		a.raise("critical", "LOW_BATTERY", "Battery voltage critically low")
	} else {
		if a.lastAlertMap["LOW_BATTERY"] {
			a.clear("LOW_BATTERY", "Battery voltage restored")
		}
	}

	if s.UPSFailed {
		a.raise("critical", "UPS_FAULT", "UPS hardware fault detected")
	} else {
		if a.lastAlertMap["UPS_FAULT"] {
			a.clear("UPS_FAULT", "UPS fault cleared")
		}
	}

	if s.Capacity < 15 {
		if a.lastAlertMap["LOW_CAPACITY"] {
			a.clear("LOW_CAPACITY", "Battery capacity recovered from low level")
		}
		a.raise("critical", "CRITICAL_CAPACITY", fmt.Sprintf("Battery capacity critically low: %.1f%%", s.Capacity))
	} else if s.Capacity < 30 {
		if a.lastAlertMap["CRITICAL_CAPACITY"] {
			a.clear("CRITICAL_CAPACITY", "Battery capacity recovered above critical level")
		}
		a.raise("warning", "LOW_CAPACITY", fmt.Sprintf("Battery capacity low: %.1f%%", s.Capacity))
	} else {
		if a.lastAlertMap["LOW_CAPACITY"] {
			a.clear("LOW_CAPACITY", "Battery capacity restored")
		}
		if a.lastAlertMap["CRITICAL_CAPACITY"] {
			a.clear("CRITICAL_CAPACITY", "Battery capacity restored above critical level")
		}
	}

	a.lastStatus = s
}

func (a *Alerter) detectTransitions(prev, cur *protocol.UPSStatus) {
	// Utility power
	if !prev.UtilityFail && cur.UtilityFail {
		a.info("UTILITY_FAIL", "市电中断，切换至电池供电")
	}
	if prev.UtilityFail && !cur.UtilityFail {
		a.info("UTILITY_RESTORED", "市电恢复")
	}

	// Bypass
	if !prev.BypassActive && cur.BypassActive {
		a.warn("BYPASS_ON", "UPS 进入旁路模式")
	}
	if prev.BypassActive && !cur.BypassActive {
		a.info("BYPASS_OFF", "UPS 退出旁路模式")
	}

	// Self test
	if !prev.TestInProgress && cur.TestInProgress {
		a.info("TEST_START", "UPS 自检开始")
	}
	if prev.TestInProgress && !cur.TestInProgress {
		a.info("TEST_END", "UPS 自检结束")
	}

	// UPS fault (persistent alert also handled above, but log edge for clarity)
	if !prev.UPSFailed && cur.UPSFailed {
		a.critical("UPS_FAULT_EDGE", "UPS 硬件故障")
	}
	if prev.UPSFailed && !cur.UPSFailed {
		a.info("UPS_FAULT_CLEARED", "UPS 故障清除")
	}

	// Battery low (persistent alert also handled above)
	if !prev.BatteryLow && cur.BatteryLow {
		a.critical("LOW_BATTERY_EDGE", "电池电压低")
	}
	if prev.BatteryLow && !cur.BatteryLow {
		a.info("LOW_BATTERY_RESTORED", "电池电压恢复")
	}

	// Shutdown active
	if !prev.ShutdownActive && cur.ShutdownActive {
		a.warn("SHUTDOWN_PENDING", "UPS 关机倒计时激活")
	}
	if prev.ShutdownActive && !cur.ShutdownActive {
		a.info("SHUTDOWN_CLEARED", "UPS 关机倒计时清除")
	}

	// Beeper
	if !prev.BeeperOn && cur.BeeperOn {
		a.info("BEEPER_ON", "UPS 蜂鸣器开启")
	}
	if prev.BeeperOn && !cur.BeeperOn {
		a.info("BEEPER_OFF", "UPS 蜂鸣器关闭")
	}

	// Battery status
	if prev.BatteryStatus != 2 && cur.BatteryStatus == 2 {
		a.warn("BATTERY_DISCHARGING", "电池开始放电")
	}
	if prev.BatteryStatus == 2 && cur.BatteryStatus != 2 {
		a.info("BATTERY_CHARGING", "电池开始充电")
	}

	// AVR heuristic: utility present and input/output differ significantly
	curAvr := !cur.UtilityFail && math.Abs(cur.InputVoltage-cur.OutputVoltage) > 10
	if !a.lastAvr && curAvr {
		a.info("AVR_ACTIVE", fmt.Sprintf("UPS 稳压工作（推断）：输入 %.1fV，输出 %.1fV", cur.InputVoltage, cur.OutputVoltage))
	}
	if a.lastAvr && !curAvr {
		a.info("AVR_INACTIVE", "UPS 退出稳压状态（推断）")
	}
	a.lastAvr = curAvr
}

func (a *Alerter) info(code, message string) {
	repository.InsertAlert(a.db, "info", code, message)
}

func (a *Alerter) warn(code, message string) {
	repository.InsertAlert(a.db, "warning", code, message)
}

func (a *Alerter) critical(code, message string) {
	repository.InsertAlert(a.db, "critical", code, message)
}

func (a *Alerter) raise(level, code, message string) {
	if a.lastAlertMap[code] {
		return // Already active, no duplicate
	}
	a.lastAlertMap[code] = true

	repository.InsertAlert(a.db, level, code, message)

	// Windows notification
	title := map[string]string{
		"warning":  "UPS Warning",
		"critical": "UPS Critical Alert",
		"info":     "UPS Info",
	}[level]

	beeep.Notify(title, message, "")
}

func (a *Alerter) clear(code, message string) {
	delete(a.lastAlertMap, code)
	repository.ResolveAlert(a.db, code)
	repository.InsertAlert(a.db, "info", code+"_RESTORED", message)
}
