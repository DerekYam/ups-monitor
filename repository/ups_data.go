package repository

import (
	"database/sql"
	"fmt"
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
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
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

// aggregationWindow returns the grouping window in seconds for a given history
// range. Smaller ranges keep raw samples; larger ranges are down-sampled so the
// chart stays responsive and readable.
func aggregationWindow(hours int) int {
	switch {
	case hours <= 1:
		return 0 // raw samples
	case hours <= 6:
		return 300 // 5 minutes
	case hours <= 24:
		return 900 // 15 minutes
	default:
		return 3600 // 1 hour
	}
}

func GetSnapshots(db *sql.DB, since time.Time, hours int) ([]protocol.UPSStatus, error) {
	window := aggregationWindow(hours)

	var query string
	if window <= 0 {
		query = `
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
		`
	} else {
		query = fmt.Sprintf(`
			SELECT
				(strftime('%%s', timestamp) / %d) * %d as bucket,
				AVG(input_voltage), AVG(output_voltage), AVG(output_power),
				AVG(load_percent), AVG(input_freq), AVG(battery_voltage), AVG(temperature), AVG(capacity),
				MAX(utility_fail), MAX(battery_low), MAX(bypass_active), MAX(ups_failed),
				MAX(test_in_progress), MAX(shutdown_active), MAX(beeper_on),
				MAX(line_status), MAX(battery_status), MAX(is_charging),
				MAX(manufacturer), MAX(model), MAX(version),
				AVG(rated_voltage), AVG(rated_frequency),
				AVG(rated_batt_voltage), AVG(rated_current), AVG(rated_power_va)
			FROM ups_snapshots
			WHERE timestamp >= ?
			GROUP BY bucket
			ORDER BY bucket ASC
		`, window, window)
	}

	rows, err := db.Query(query, since)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var results []protocol.UPSStatus
	for rows.Next() {
		var s protocol.UPSStatus
		var ts time.Time
		var inputVoltage, outputVoltage, outputPower, loadPercent, inputFreq float64
		var batteryVoltage, temperature, capacity float64
		var uf, bl, ba, uf2, tip, sa, bo, lineStatus, batteryStatus, isCharging int
		var manufacturer, model, version string
		var ratedVoltage, ratedFrequency, ratedBattVoltage, ratedCurrent, ratedPowerVA float64

		if window <= 0 {
			if err := rows.Scan(&ts,
				&inputVoltage, &outputVoltage, &outputPower, &loadPercent, &inputFreq,
				&batteryVoltage, &temperature, &capacity,
				&uf, &bl, &ba, &uf2, &tip, &sa, &bo,
				&lineStatus, &batteryStatus, &isCharging,
				&manufacturer, &model, &version,
				&ratedVoltage, &ratedFrequency,
				&ratedBattVoltage, &ratedCurrent, &ratedPowerVA,
			); err != nil {
				return nil, err
			}
		} else {
			var bucket int64
			if err := rows.Scan(&bucket,
				&inputVoltage, &outputVoltage, &outputPower, &loadPercent, &inputFreq,
				&batteryVoltage, &temperature, &capacity,
				&uf, &bl, &ba, &uf2, &tip, &sa, &bo,
				&lineStatus, &batteryStatus, &isCharging,
				&manufacturer, &model, &version,
				&ratedVoltage, &ratedFrequency,
				&ratedBattVoltage, &ratedCurrent, &ratedPowerVA,
			); err != nil {
				return nil, err
			}
			ts = time.Unix(bucket, 0)
		}

		s.Timestamp = ts
		s.InputVoltage = inputVoltage
		s.OutputVoltage = outputVoltage
		s.OutputPower = outputPower
		s.LoadPercent = int(loadPercent + 0.5)
		s.InputFreq = inputFreq
		s.BatteryVoltage = batteryVoltage
		s.Temperature = temperature
		s.Capacity = capacity
		s.UtilityFail = uf != 0
		s.BatteryLow = bl != 0
		s.BypassActive = ba != 0
		s.UPSFailed = uf2 != 0
		s.TestInProgress = tip != 0
		s.ShutdownActive = sa != 0
		s.BeeperOn = bo != 0
		s.LineStatus = lineStatus
		s.BatteryStatus = batteryStatus
		s.IsCharging = isCharging != 0
		s.Manufacturer = manufacturer
		s.Model = model
		s.Version = version
		s.RatedVoltage = ratedVoltage
		s.RatedFrequency = ratedFrequency
		s.RatedBattVoltage = ratedBattVoltage
		s.RatedCurrent = ratedCurrent
		s.RatedPowerVA = ratedPowerVA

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
