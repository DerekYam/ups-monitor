package protocol

import "time"

type SBits struct {
	UtilityFail    bool
	BatteryLow     bool
	BypassActive   bool
	UPSFailed      bool
	UPSType        bool // true=online, false=standby
	TestInProgress bool
	ShutdownActive bool
	BeeperOn       bool
}

type UPSStatus struct {
	Timestamp time.Time

	// Q1 physical quantities
	InputVoltage   float64
	OutputVoltage  float64
	OutputPower    float64
	LoadPercent    int
	InputFreq      float64
	BatteryVoltage float64
	Temperature    float64
	Capacity       float64

	// S byte bit flags
	SBits

	// U and F bytes from Q1
	LineStatus    int  // 0=abnormal 1=normal
	BatteryStatus int  // 0=idle 1=charging 2=discharging
	IsCharging    bool // BatteryStatus==1 && LineStatus==1

	// F command
	Manufacturer string
	Model        string
	Version      string

	// QF/QV rated values
	RatedVoltage     float64
	RatedFrequency   float64
	RatedBattVoltage float64
	RatedCurrent     float64
	RatedPowerVA     float64
}
