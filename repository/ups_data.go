package repository

import (
	"database/sql"
	"time"

	"ups-monitor/protocol"
)

func InsertSnapshot(db *sql.DB, s *protocol.UPSStatus) error {
	_, err := db.Exec(`
		INSERT INTO ups_snapshots (
			timestamp, input_voltage, output_voltage, output_power,
			load_percent, input_freq, battery_voltage, temperature, capacity,
			utility_fail, battery_low, bypass_active, ups_failed,
			test_in_progress, shutdown_active, beeper_on,
			line_status, battery_status, is_charging,
			manufacturer, model, version,
			rated_voltage, rated_frequency,
			rated_batt_voltage, rated_current, rated_power_va
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		s.Timestamp, s.InputVoltage, s.OutputVoltage, s.OutputPower,
		s.LoadPercent, s.InputFreq, s.BatteryVoltage, s.Temperature, s.Capacity,
		boolToInt(s.UtilityFail), boolToInt(s.BatteryLow), boolToInt(s.BypassActive), boolToInt(s.UPSFailed),
		boolToInt(s.TestInProgress), boolToInt(s.ShutdownActive), boolToInt(s.BeeperOn),
		s.LineStatus, s.BatteryStatus, boolToInt(s.IsCharging),
		s.Manufacturer, s.Model, s.Version,
		s.RatedVoltage, s.RatedFrequency,
		s.RatedBattVoltage, s.RatedCurrent, s.RatedPowerVA,
	)
	return err
}

func GetSnapshots(db *sql.DB, since time.Time) ([]protocol.UPSStatus, error) {
	rows, err := db.Query(`
		SELECT timestamp, input_voltage, output_voltage, output_power,
			load_percent, input_freq, battery_voltage, temperature, capacity,
			utility_fail, battery_low, bypass_active, ups_failed,
			test_in_progress, shutdown_active, beeper_on,
			line_status, battery_status, is_charging,
			manufacturer, model, version,
			rated_voltage, rated_frequency,
			rated_batt_voltage, rated_current, rated_power_va
		FROM ups_snapshots WHERE timestamp >= ?
		ORDER BY timestamp ASC
	`, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []protocol.UPSStatus
	for rows.Next() {
		var s protocol.UPSStatus
		var uf, bl, ba, uf2, tip, sa, bo, ic int
		if err := rows.Scan(&s.Timestamp, &s.InputVoltage, &s.OutputVoltage, &s.OutputPower,
			&s.LoadPercent, &s.InputFreq, &s.BatteryVoltage, &s.Temperature, &s.Capacity,
			&uf, &bl, &ba, &uf2, &tip, &sa, &bo,
			&s.LineStatus, &s.BatteryStatus, &ic,
			&s.Manufacturer, &s.Model, &s.Version,
			&s.RatedVoltage, &s.RatedFrequency,
			&s.RatedBattVoltage, &s.RatedCurrent, &s.RatedPowerVA,
		); err != nil {
			return nil, err
		}
		s.UtilityFail = uf != 0
		s.BatteryLow = bl != 0
		s.BypassActive = ba != 0
		s.UPSFailed = uf2 != 0
		s.TestInProgress = tip != 0
		s.ShutdownActive = sa != 0
		s.BeeperOn = bo != 0
		s.IsCharging = ic != 0
		results = append(results, s)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return results, nil
}

func CleanOldData(db *sql.DB) error {
	_, err := db.Exec(`DELETE FROM ups_snapshots WHERE timestamp < datetime('now', '-7 days')`)
	if err != nil {
		return err
	}
	_, err = db.Exec(`DELETE FROM alert_events WHERE timestamp < datetime('now', '-7 days')`)
	return err
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
