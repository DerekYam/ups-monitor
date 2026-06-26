package repository

import (
	"os"
	"testing"
	"time"

	"ups-monitor/protocol"
)

func TestInsertAndGetSnapshots(t *testing.T) {
	dbPath := "/tmp/ups_monitor_test.db"
	_ = os.Remove(dbPath)

	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	s := &protocol.UPSStatus{
		Timestamp:      time.Now(),
		InputVoltage:   220,
		OutputVoltage:  220,
		OutputPower:    100,
		LoadPercent:    20,
		InputFreq:      50,
		BatteryVoltage: 13.5,
		Temperature:    25,
		Capacity:       100,
		LineStatus:     1,
		BatteryStatus:  1,
		IsCharging:     true,
	}
	if err := InsertSnapshot(db, s); err != nil {
		t.Fatalf("insert snapshot: %v", err)
	}

	snapshots, err := GetSnapshots(db, time.Now().Add(-time.Hour), 1)
	if err != nil {
		t.Fatalf("get snapshots: %v", err)
	}
	if len(snapshots) != 1 {
		t.Fatalf("expected 1 snapshot, got %d", len(snapshots))
	}
	got := snapshots[0]
	if got.InputVoltage != s.InputVoltage {
		t.Errorf("input voltage mismatch: got %v, want %v", got.InputVoltage, s.InputVoltage)
	}
	if got.LoadPercent != s.LoadPercent {
		t.Errorf("load percent mismatch: got %v, want %v", got.LoadPercent, s.LoadPercent)
	}
}
