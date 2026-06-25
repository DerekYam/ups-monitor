package service

import (
	"database/sql"
	"fmt"

	"ups-monitor/protocol"
	"ups-monitor/repository"

	"github.com/gen2brain/beeep"
)

type Alerter struct {
	db           *sql.DB
	lastAlertMap map[string]bool // code -> currently active
}

func NewAlerter(db *sql.DB) *Alerter {
	return &Alerter{
		db:           db,
		lastAlertMap: make(map[string]bool),
	}
}

func (a *Alerter) Evaluate(s *protocol.UPSStatus, connected bool, consecutiveFails int) {
	if !connected {
		if consecutiveFails >= 3 {
			a.raise("critical", "COMM_LOST", "UPS communication lost - 3 consecutive failures")
		}
		return
	}
	// Connection restored
	if a.lastAlertMap["COMM_LOST"] {
		a.clear("COMM_LOST", "UPS communication restored")
	}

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
