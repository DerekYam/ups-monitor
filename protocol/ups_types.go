package protocol

import "time"

type SBits struct {
	UtilityFail    bool `json:"utilityFail"`
	BatteryLow     bool `json:"batteryLow"`
	BypassActive   bool `json:"bypassActive"`
	UPSFailed      bool `json:"upsFailed"`
	UPSType        bool `json:"upstype"` // true=online, false=standby
	TestInProgress bool `json:"testInProgress"`
	ShutdownActive bool `json:"shutdownActive"`
	BeeperOn       bool `json:"beeperOn"`
}

type UPSStatus struct {
	Timestamp time.Time `json:"timestamp"`

	// Q1 physical quantities
	InputVoltage   float64 `json:"inputVoltage"`
	OutputVoltage  float64 `json:"outputVoltage"`
	OutputPower    float64 `json:"outputPower"`
	LoadPercent    int     `json:"loadPercent"`
	InputFreq      float64 `json:"inputFreq"`
	BatteryVoltage float64 `json:"batteryVoltage"`
	Temperature    float64 `json:"temperature"`
	Capacity       float64 `json:"capacity"`

	// S byte bit flags
	SBits `json:",inline"`

	// U and F bytes from Q1
	LineStatus    int  `json:"lineStatus"`    // 0=abnormal 1=normal
	BatteryStatus int  `json:"batteryStatus"` // 0=idle 1=charging 2=discharging
	IsCharging    bool `json:"isCharging"`    // BatteryStatus==1 && LineStatus==1

	// F command
	Manufacturer string `json:"manufacturer"`
	Model        string `json:"model"`
	Version      string `json:"version"`

	// QF/QV rated values
	RatedVoltage     float64 `json:"ratedVoltage"`
	RatedFrequency   float64 `json:"ratedFrequency"`
	RatedBattVoltage float64 `json:"ratedBattVoltage"`
	RatedCurrent     float64 `json:"ratedCurrent"`
	RatedPowerVA     float64 `json:"ratedPowerVA"`
}
