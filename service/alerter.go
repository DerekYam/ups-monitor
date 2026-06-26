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
	lastCommFails int // last reported consecutive failure count for COMM_LOST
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
			msg := fmt.Sprintf("UPS communication lost - %d consecutive failures", consecutiveFails)
			if !a.lastAlertMap["COMM_LOST"] {
				a.raise("critical", "COMM_LOST", msg)
				a.lastCommFails = consecutiveFails
			} else if consecutiveFails != a.lastCommFails {
				// Update the active alert message as the failure count grows
				a.updateAlert("COMM_LOST", msg)
				a.lastCommFails = consecutiveFails
			}
		}
		return
	}

	// Connection restored
	if a.lastAlertMap["COMM_LOST"] || repository.HasActiveAlert(a.db, "COMM_LOST") {
		a.clear("COMM_LOST", "UPS communication restored")
		a.lastCommFails = 0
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
		a.info("UTILITY_FAIL", "Utility power lost, running on battery")
	}
	if prev.UtilityFail && !cur.UtilityFail {
		a.info("UTILITY_RESTORED", "Utility power restored")
	}

	// Bypass
	if !prev.BypassActive && cur.BypassActive {
		a.warn("BYPASS_ON", "UPS bypass mode active")
	}
	if prev.BypassActive && !cur.BypassActive {
		a.info("BYPASS_OFF", "UPS bypass mode cleared")
	}

	// Self test
	if !prev.TestInProgress && cur.TestInProgress {
		a.info("TEST_START", "UPS self-test started")
	}
	if prev.TestInProgress && !cur.TestInProgress {
		a.info("TEST_END", "UPS self-test ended")
	}

	// UPS fault (persistent alert also handled above, but log edge for clarity)
	if !prev.UPSFailed && cur.UPSFailed {
		a.critical("UPS_FAULT_EDGE", "UPS hardware fault")
	}
	if prev.UPSFailed && !cur.UPSFailed {
		a.info("UPS_FAULT_CLEARED", "UPS fault cleared")
	}

	// Battery low (persistent alert also handled above)
	if !prev.BatteryLow && cur.BatteryLow {
		a.critical("LOW_BATTERY_EDGE", "Battery voltage low")
	}
	if prev.BatteryLow && !cur.BatteryLow {
		a.info("LOW_BATTERY_RESTORED", "Battery voltage restored")
	}

	// Shutdown active
	if !prev.ShutdownActive && cur.ShutdownActive {
		a.warn("SHUTDOWN_PENDING", "UPS shutdown countdown active")
	}
	if prev.ShutdownActive && !cur.ShutdownActive {
		a.info("SHUTDOWN_CLEARED", "UPS shutdown countdown cleared")
	}

	// Beeper
	if !prev.BeeperOn && cur.BeeperOn {
		a.info("BEEPER_ON", "UPS beeper on")
	}
	if prev.BeeperOn && !cur.BeeperOn {
		a.info("BEEPER_OFF", "UPS beeper off")
	}

	// Battery status
	if prev.BatteryStatus != 2 && cur.BatteryStatus == 2 {
		a.warn("BATTERY_DISCHARGING", "Battery discharging")
	}
	if prev.BatteryStatus == 2 && cur.BatteryStatus != 2 {
		a.info("BATTERY_CHARGING", "Battery charging")
	}

	// AVR heuristic: utility present and input/output differ significantly
	curAvr := !cur.UtilityFail && math.Abs(cur.InputVoltage-cur.OutputVoltage) > 10
	if !a.lastAvr && curAvr {
		a.info("AVR_ACTIVE", fmt.Sprintf("AVR active (inferred): input %.1fV, output %.1fV", cur.InputVoltage, cur.OutputVoltage))
	}
	if a.lastAvr && !curAvr {
		a.info("AVR_INACTIVE", "AVR inactive (inferred)")
	}
	a.lastAvr = curAvr
}

func (a *Alerter) info(code, message string) {
	repository.InsertEvent(a.db, "info", code, message)
}

func (a *Alerter) warn(code, message string) {
	repository.InsertEvent(a.db, "warning", code, message)
}

func (a *Alerter) critical(code, message string) {
	repository.InsertEvent(a.db, "critical", code, message)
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
	repository.InsertEvent(a.db, "info", code+"_RESTORED", message)
}

func (a *Alerter) updateAlert(code, message string) {
	repository.UpdateAlertMessage(a.db, code, message)
}
