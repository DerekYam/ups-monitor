package repository

import (
	"database/sql"
	_ "github.com/mattn/go-sqlite3"
)

const schema = `
CREATE TABLE IF NOT EXISTS ups_snapshots (
    id               INTEGER PRIMARY KEY AUTOINCREMENT,
    timestamp        DATETIME NOT NULL DEFAULT (datetime('now')),
    input_voltage    REAL, output_voltage REAL, output_power REAL,
    load_percent     INTEGER, input_freq REAL, battery_voltage REAL,
    temperature      REAL, capacity REAL,
    utility_fail     INTEGER, battery_low INTEGER, bypass_active INTEGER,
    ups_failed       INTEGER, test_in_progress INTEGER, shutdown_active INTEGER, beeper_on INTEGER,
    line_status      INTEGER, battery_status INTEGER, is_charging INTEGER,
    manufacturer     TEXT, model TEXT, version TEXT,
    rated_voltage    REAL, rated_frequency REAL,
    rated_batt_voltage REAL, rated_current REAL, rated_power_va REAL
);
CREATE INDEX IF NOT EXISTS idx_snapshots_ts ON ups_snapshots(timestamp);

CREATE TABLE IF NOT EXISTS alert_events (
    id        INTEGER PRIMARY KEY AUTOINCREMENT,
    timestamp DATETIME NOT NULL DEFAULT (datetime('now')),
    level     TEXT NOT NULL,
    code      TEXT NOT NULL,
    message   TEXT NOT NULL,
    resolved  INTEGER DEFAULT 0
);
CREATE INDEX IF NOT EXISTS idx_alerts_ts ON alert_events(timestamp);
`

func NewDB(path string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", path+"?_journal_mode=WAL")
	if err != nil {
		return nil, err
	}
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, err
	}
	return db, nil
}
