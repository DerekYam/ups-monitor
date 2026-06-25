package protocol

import (
	"testing"
)

func TestParseQ1(t *testing.T) {
	raw := []byte("(220.5 220.0 150.0 045 50.0 0 27.00 35.0 1 1 100.0\r")
	status, err := ParseQ1(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status.InputVoltage != 220.5 {
		t.Errorf("InputVoltage = %v, want 220.5", status.InputVoltage)
	}
	if status.OutputVoltage != 220.0 {
		t.Errorf("OutputVoltage = %v, want 220.0", status.OutputVoltage)
	}
	if status.OutputPower != 150.0 {
		t.Errorf("OutputPower = %v, want 150.0", status.OutputPower)
	}
	if status.LoadPercent != 45 {
		t.Errorf("LoadPercent = %v, want 45", status.LoadPercent)
	}
	if status.InputFreq != 50.0 {
		t.Errorf("InputFreq = %v, want 50.0", status.InputFreq)
	}
	if status.BatteryVoltage != 27.0 {
		t.Errorf("BatteryVoltage = %v, want 27.0", status.BatteryVoltage)
	}
	if status.Temperature != 35.0 {
		t.Errorf("Temperature = %v, want 35.0", status.Temperature)
	}
	if status.LineStatus != 1 {
		t.Errorf("LineStatus = %v, want 1", status.LineStatus)
	}
	if status.BatteryStatus != 1 {
		t.Errorf("BatteryStatus = %v, want 1", status.BatteryStatus)
	}
	if !status.IsCharging {
		t.Error("IsCharging should be true when BatteryStatus=1 and LineStatus=1")
	}
	if status.Capacity != 100.0 {
		t.Errorf("Capacity = %v, want 100.0", status.Capacity)
	}
}

func TestParseSByte(t *testing.T) {
	tests := []struct {
		s    byte
		want SBits
	}{
		{0x00, SBits{}}, // all clear
		{0x01, SBits{UtilityFail: true}},
		{0x04, SBits{BypassActive: true}},
		{0x20, SBits{TestInProgress: true}},
		{0x08, SBits{UPSFailed: true}},
		{0x0F, SBits{UtilityFail: true, BatteryLow: true, BypassActive: true, UPSFailed: true}},
	}
	for _, tt := range tests {
		got := parseSBits(tt.s)
		if got != tt.want {
			t.Errorf("parseSBits(0x%02X) = %+v, want %+v", tt.s, got, tt.want)
		}
	}
}

func TestParseQ1_BatteryDischarge(t *testing.T) {
	raw := []byte("(220.5 220.0 000.0 030 50.0 1 25.20 30.0 0 2 090.0\r")
	status, err := ParseQ1(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if status.BatteryStatus != 2 {
		t.Errorf("BatteryStatus = %v, want 2 (discharging)", status.BatteryStatus)
	}
	if status.IsCharging {
		t.Error("IsCharging should be false when BatteryStatus=2")
	}
	if status.Capacity != 90.0 {
		t.Errorf("Capacity = %v, want 90.0", status.Capacity)
	}
}

func TestParseQ1_ErrorShortFrame(t *testing.T) {
	raw := []byte("(220.5 220.0\r")
	_, err := ParseQ1(raw)
	if err == nil {
		t.Error("expected error for short frame, got nil")
	}
}

func TestParseF(t *testing.T) {
	raw := []byte("#SANTAK   CASTLE1K  2.01\r")
	manu, model, ver, err := ParseF(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if manu != "SANTAK" {
		t.Errorf("manufacturer = %q, want %q", manu, "SANTAK")
	}
	if model != "CASTLE1K" {
		t.Errorf("model = %q, want %q", model, "CASTLE1K")
	}
	if ver != "2.01" {
		t.Errorf("version = %q, want %q", ver, "2.01")
	}
}

func TestParseF_Short(t *testing.T) {
	raw := []byte("#ONLYTWO\r")
	_, _, _, err := ParseF(raw)
	if err == nil {
		t.Error("expected error for short F response, got nil")
	}
}

func TestParseQF(t *testing.T) {
	raw := []byte("(010.0 50.0 1000\r")
	ratedCurrent, ratedFreq, ratedVA, err := ParseQF(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ratedCurrent != 10.0 {
		t.Errorf("ratedCurrent = %v, want 10.0", ratedCurrent)
	}
	if ratedFreq != 50.0 {
		t.Errorf("ratedFrequency = %v, want 50.0", ratedFreq)
	}
	if ratedVA != 1000.0 {
		t.Errorf("ratedPowerVA = %v, want 1000.0", ratedVA)
	}
}

func TestParseQF_Short(t *testing.T) {
	raw := []byte("(010.0\r")
	_, _, _, err := ParseQF(raw)
	if err == nil {
		t.Error("expected error for short QF response, got nil")
	}
}

func TestParseQV(t *testing.T) {
	raw := []byte("(220.0 50.0\r")
	ratedVoltage, ratedFreq, err := ParseQV(raw)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ratedVoltage != 220.0 {
		t.Errorf("ratedVoltage = %v, want 220.0", ratedVoltage)
	}
	if ratedFreq != 50.0 {
		t.Errorf("ratedFrequency = %v, want 50.0", ratedFreq)
	}
}

func TestParseQV_Short(t *testing.T) {
	raw := []byte("(010.0\r")
	_, _, err := ParseQV(raw)
	if err == nil {
		t.Error("expected error for short QV response, got nil")
	}
}
