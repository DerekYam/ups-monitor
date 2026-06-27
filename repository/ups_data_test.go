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

func TestGetSnapshotsAggregation(t *testing.T) {
	dbPath := "/tmp/ups_monitor_agg_test.db"
	for _, p := range []string{dbPath, dbPath + "-wal", dbPath + "-shm"} {
		_ = os.Remove(p)
	}

	db, err := NewDB(dbPath)
	if err != nil {
		t.Fatalf("open db: %v", err)
	}
	defer db.Close()

	now := time.Now()
	// Insert one snapshot every 10 minutes over the last 8 hours.
	for i := 0; i < 48; i++ {
		ts := now.Add(-time.Duration(i) * 10 * time.Minute)
		s := &protocol.UPSStatus{
			Timestamp:      ts,
			InputVoltage:   220 + float64(i),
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
	}

	for _, tc := range []struct {
		hours       int
		wantMinRows int
	}{
		{1, 6},   // raw samples, 6 of the 48 snapshots fall in the last hour
		{6, 36},  // 5-minute buckets, one per 10-minute snapshot over 6 hours
		{24, 30}, // 15-minute buckets across 8 hours of data
		{168, 8}, // 1-hour buckets across 8 hours of data
	} {
		since := now.Add(-time.Duration(tc.hours) * time.Hour)
		snapshots, err := GetSnapshots(db, since, tc.hours)
		if err != nil {
			t.Fatalf("hours=%d: %v", tc.hours, err)
		}
		if len(snapshots) < tc.wantMinRows {
			t.Errorf("hours=%d: expected at least %d rows, got %d", tc.hours, tc.wantMinRows, len(snapshots))
		}
		// Verify timestamps are ascending.
		for i := 1; i < len(snapshots); i++ {
			if !snapshots[i].Timestamp.After(snapshots[i-1].Timestamp) {
				t.Errorf("hours=%d: timestamps not ascending at index %d", tc.hours, i)
			}
		}
	}
}
