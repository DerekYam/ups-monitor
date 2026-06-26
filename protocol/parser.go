package protocol

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func parseSBits(s byte) SBits {
	return SBits{
		UtilityFail:    s&0x01 != 0,
		BatteryLow:     s&0x02 != 0,
		BypassActive:   s&0x04 != 0,
		UPSFailed:      s&0x08 != 0,
		UPSType:        s&0x10 != 0,
		TestInProgress: s&0x20 != 0,
		ShutdownActive: s&0x40 != 0,
		BeeperOn:       s&0x80 != 0,
	}
}

func ParseQ1(raw []byte) (*UPSStatus, error) {
	s := strings.TrimSpace(string(raw))
	s = strings.TrimPrefix(s, "(")
	s = strings.TrimSuffix(s, "\r")
	fields := strings.Fields(s)
	if len(fields) < 11 {
		return nil, fmt.Errorf("Q1: expected 11 fields, got %d in %q", len(fields), s)
	}

	status := &UPSStatus{Timestamp: time.Now()}

	status.InputVoltage, _ = strconv.ParseFloat(fields[0], 64)
	status.OutputVoltage, _ = strconv.ParseFloat(fields[1], 64)
	status.OutputPower, _ = strconv.ParseFloat(fields[2], 64)
	status.LoadPercent, _ = strconv.Atoi(fields[3])
	status.InputFreq, _ = strconv.ParseFloat(fields[4], 64)

	// S byte: decimal, fallback to hex
	sByte, err := strconv.ParseUint(fields[5], 10, 8)
	if err != nil {
		sByte, err = strconv.ParseUint(fields[5], 16, 8)
		if err != nil {
			return nil, fmt.Errorf("Q1: invalid S byte %q", fields[5])
		}
	}
	status.SBits = parseSBits(byte(sByte))

	status.BatteryVoltage, _ = strconv.ParseFloat(fields[6], 64)
	status.Temperature, _ = strconv.ParseFloat(fields[7], 64)

	lineStatus, _ := strconv.Atoi(fields[8])
	status.LineStatus = lineStatus

	battStatus, _ := strconv.Atoi(fields[9])
	status.BatteryStatus = battStatus
	status.IsCharging = battStatus == 1 && lineStatus == 1

	status.Capacity, _ = strconv.ParseFloat(fields[10], 64)

	return status, nil
}

// ParseMegaUSB parses the 8-field Mega(USB) status string returned by some
// MEC0003-based UPSes via USB string descriptors.
// Example: "(230.0 000.0 231.0 012 50.0 27.2 29.0 00001000"
func ParseMegaUSB(raw []byte) (*UPSStatus, error) {
	s := strings.TrimSpace(string(raw))
	s = strings.TrimPrefix(s, "(")
	s = strings.TrimSuffix(s, "\r")
	fields := strings.Fields(s)
	if len(fields) < 8 {
		return nil, fmt.Errorf("MegaUSB: expected 8 fields, got %d in %q", len(fields), s)
	}

	status := &UPSStatus{Timestamp: time.Now()}

	status.InputVoltage, _ = strconv.ParseFloat(fields[0], 64)
	// fields[1] is usually the input voltage fault/transfer point, not output.
	status.OutputVoltage, _ = strconv.ParseFloat(fields[2], 64)
	status.LoadPercent, _ = strconv.Atoi(fields[3])
	status.InputFreq, _ = strconv.ParseFloat(fields[4], 64)
	status.BatteryVoltage, _ = strconv.ParseFloat(fields[5], 64)
	if fields[6] != "--.-" && fields[6] != "@@@@" {
		status.Temperature, _ = strconv.ParseFloat(fields[6], 64)
	}

	// SBits are encoded as an 8-character binary string, e.g. "00001000".
	// Character 0 = UtilityFail, 1 = BatteryLow, 2 = BypassActive,
	// 3 = UPSFailed, 4 = UPSType(online), 5 = TestInProgress,
	// 6 = ShutdownActive, 7 = BeeperOn.
	if len(fields[7]) == 8 {
		b := uint8(0)
		for i := 0; i < 8; i++ {
			if fields[7][i] == '1' {
				b |= 1 << i
			}
		}
		status.SBits = parseSBits(b)
	}

	status.UtilityFail = status.SBits.UtilityFail
	status.LineStatus = 1
	if status.UtilityFail {
		status.LineStatus = 0
		status.BatteryStatus = 2
	} else if status.BatteryVoltage > 0 {
		status.BatteryStatus = 1
		status.IsCharging = true
	}

	return status, nil
}

// ParseF parses F command response: "#COMPANY  MODEL   VERSION"
func ParseF(raw []byte) (manufacturer, model, version string, err error) {
	s := strings.TrimSpace(string(raw))
	// Response may look like "#SANTAK   CASTLE1K  2.01"
	s = strings.TrimPrefix(s, "#")
	// Multiple spaces separate the three fields
	parts := strings.Fields(s)
	if len(parts) < 3 {
		return "", "", "", fmt.Errorf("F: expected 3 fields, got %d in %q", len(parts), s)
	}
	manufacturer = parts[0]
	model = parts[1]
	version = parts[2]
	return manufacturer, model, version, nil
}

// ParseQF parses QF response: "(FFF.F FFF FF.F)"
func ParseQF(raw []byte) (ratedCurrent, ratedFrequency, ratedPowerVA float64, err error) {
	s := strings.TrimSpace(string(raw))
	s = strings.TrimPrefix(s, "(")
	s = strings.TrimSuffix(s, "\r")
	fields := strings.Fields(s)
	if len(fields) < 3 {
		return 0, 0, 0, fmt.Errorf("QF: expected 3 fields, got %d in %q", len(fields), s)
	}
	// QF response order: rated current, rated frequency, rated power (VA)
	ratedCurrent, _ = strconv.ParseFloat(fields[0], 64)
	ratedFrequency, _ = strconv.ParseFloat(fields[1], 64)
	ratedPowerVA, _ = strconv.ParseFloat(fields[2], 64)
	return ratedCurrent, ratedFrequency, ratedPowerVA, nil
}

// ParseQV parses QV response: "(VVV.V FFF.F)"
func ParseQV(raw []byte) (ratedVoltage, ratedFrequency float64, err error) {
	s := strings.TrimSpace(string(raw))
	s = strings.TrimPrefix(s, "(")
	s = strings.TrimSuffix(s, "\r")
	fields := strings.Fields(s)
	if len(fields) < 2 {
		return 0, 0, fmt.Errorf("QV: expected 2 fields, got %d in %q", len(fields), s)
	}
	ratedVoltage, _ = strconv.ParseFloat(fields[0], 64)
	ratedFrequency, _ = strconv.ParseFloat(fields[1], 64)
	return ratedVoltage, ratedFrequency, nil
}
