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

	result, err := db.Exec(
		`INSERT INTO alert_events (timestamp, level, code, message) VALUES (datetime('now'), ?, ?, ?)`,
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

func GetAlerts(db *sql.DB, level string, page, pageSize int) ([]AlertEvent, int, error) {
	var query string
	var total int
	args := []interface{}{pageSize, (page - 1) * pageSize}

	if level == "" || level == "all" {
		db.QueryRow(`SELECT COUNT(*) FROM alert_events`).Scan(&total)
		query = `SELECT id, timestamp, level, code, message, resolved FROM alert_events ORDER BY timestamp DESC LIMIT ? OFFSET ?`
	} else {
		db.QueryRow(`SELECT COUNT(*) FROM alert_events WHERE level = ?`, level).Scan(&total)
		query = `SELECT id, timestamp, level, code, message, resolved FROM alert_events WHERE level = ? ORDER BY timestamp DESC LIMIT ? OFFSET ?`
		args = []interface{}{level, pageSize, (page - 1) * pageSize}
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
		rows.Scan(&a.ID, &a.Timestamp, &a.Level, &a.Code, &a.Message, &resolved)
		a.Resolved = resolved != 0
		alerts = append(alerts, a)
	}
	return alerts, total, rows.Err()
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
		rows.Scan(&a.ID, &a.Timestamp, &a.Level, &a.Code, &a.Message, &resolved)
		a.Resolved = resolved != 0
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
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
		rows.Scan(&a.ID, &a.Timestamp, &a.Level, &a.Code, &a.Message, &resolved)
		a.Resolved = resolved != 0
		alerts = append(alerts, a)
	}
	return alerts, rows.Err()
}
