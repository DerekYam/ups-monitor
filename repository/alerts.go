package repository

import (
	"database/sql"
	"time"
)

type AlertEvent struct {
	ID        int64     `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Level     string    `json:"level"`
	Code      string    `json:"code"`
	Message   string    `json:"message"`
	Resolved  bool      `json:"resolved"`
}

func InsertAlert(db *sql.DB, level, code, message string) (int64, error) {
	// Check if unresolved alert with same code exists
	var existingID int64
	err := db.QueryRow(
		`SELECT id FROM alert_events WHERE code = ? AND resolved = 0 LIMIT 1`,
		code,
	).Scan(&existingID)
	if err == nil {
		// Already exists, skip
		return existingID, nil
	}
	if err != sql.ErrNoRows {
		return 0, err
	}

	result, err := db.Exec(
		`INSERT INTO alert_events (timestamp, level, code, message) VALUES (datetime('now'), ?, ?, ?)`,
		level, code, message,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

// InsertEvent records a one-time event and immediately marks it resolved so
// that future events with the same code are not de-duplicated by InsertAlert.
func InsertEvent(db *sql.DB, level, code, message string) (int64, error) {
	result, err := db.Exec(
		`INSERT INTO alert_events (timestamp, level, code, message, resolved) VALUES (datetime('now'), ?, ?, ?, 1)`,
		level, code, message,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func ResolveAlert(db *sql.DB, code string) error {
	_, err := db.Exec(
		`UPDATE alert_events SET resolved = 1 WHERE code = ? AND resolved = 0`,
		code,
	)
	return err
}

func UpdateAlertMessage(db *sql.DB, code, message string) error {
	_, err := db.Exec(
		`UPDATE alert_events SET message = ? WHERE code = ? AND resolved = 0`,
		message, code,
	)
	return err
}

func HasActiveAlert(db *sql.DB, code string) bool {
	var existingID int64
	err := db.QueryRow(
		`SELECT id FROM alert_events WHERE code = ? AND resolved = 0 LIMIT 1`,
		code,
	).Scan(&existingID)
	return err == nil
}

func GetAlerts(db *sql.DB, level string, page, pageSize int) ([]AlertEvent, int, error) {
	if page < 1 {
		page = 1
	}
	if pageSize < 1 {
		pageSize = 50
	}

	var query string
	var total int
	offset := (page - 1) * pageSize

	if level == "" || level == "all" {
		err := db.QueryRow(`SELECT COUNT(*) FROM alert_events`).Scan(&total)
		if err != nil {
			return nil, 0, err
		}
		query = `SELECT id, timestamp, level, code, message, resolved FROM alert_events ORDER BY timestamp DESC LIMIT ? OFFSET ?`
	} else {
		err := db.QueryRow(`SELECT COUNT(*) FROM alert_events WHERE level = ?`, level).Scan(&total)
		if err != nil {
			return nil, 0, err
		}
		query = `SELECT id, timestamp, level, code, message, resolved FROM alert_events WHERE level = ? ORDER BY timestamp DESC LIMIT ? OFFSET ?`
	}

	args := []interface{}{pageSize, offset}
	if level != "" && level != "all" {
		args = []interface{}{level, pageSize, offset}
	}

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var alerts []AlertEvent
	for rows.Next() {
		var a AlertEvent
		var resolved int
		if err := rows.Scan(&a.ID, &a.Timestamp, &a.Level, &a.Code, &a.Message, &resolved); err != nil {
			return nil, 0, err
		}
		a.Resolved = resolved != 0
		alerts = append(alerts, a)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	return alerts, total, nil
}

func GetActiveAlerts(db *sql.DB) ([]AlertEvent, error) {
	rows, err := db.Query(
		`SELECT id, timestamp, level, code, message, resolved FROM alert_events WHERE resolved = 0 ORDER BY timestamp DESC`,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []AlertEvent
	for rows.Next() {
		var a AlertEvent
		var resolved int
		if err := rows.Scan(&a.ID, &a.Timestamp, &a.Level, &a.Code, &a.Message, &resolved); err != nil {
			return nil, err
		}
		a.Resolved = resolved != 0
		alerts = append(alerts, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return alerts, nil
}

func GetRecentAlerts(db *sql.DB, limit int) ([]AlertEvent, error) {
	rows, err := db.Query(
		`SELECT id, timestamp, level, code, message, resolved FROM alert_events ORDER BY timestamp DESC LIMIT ?`,
		limit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var alerts []AlertEvent
	for rows.Next() {
		var a AlertEvent
		var resolved int
		if err := rows.Scan(&a.ID, &a.Timestamp, &a.Level, &a.Code, &a.Message, &resolved); err != nil {
			return nil, err
		}
		a.Resolved = resolved != 0
		alerts = append(alerts, a)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return alerts, nil
}
