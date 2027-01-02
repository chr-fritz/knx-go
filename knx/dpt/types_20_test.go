// Copyright 2022 Dominik Dumont.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"fmt"
	"maps"
	"reflect"
	"slices"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDPT_20102(t *testing.T) {
	knxValue := []byte{0, 4}
	dptValue := DPT_20102(4)

	var tmpDPT DPT_20102
	assert.NoError(t, tmpDPT.Unpack(knxValue))
	assert.Equal(t, dptValue, tmpDPT)

	assert.Equal(t, knxValue, dptValue.Pack())

	assert.Equal(t, "Building Protection", dptValue.String())
}

func TestDPT_20105(t *testing.T) {
	knxValue := []byte{0, 9}
	dptValue := DPT_20105(9)

	tmpDPT, ok := Produce("20.105")
	assert.True(t, ok)
	assert.NoError(t, tmpDPT.Unpack(knxValue))
	assert.Equal(t, &dptValue, tmpDPT)

	assert.Equal(t, knxValue, dptValue.Pack())

	assert.Equal(t, "Fan only", dptValue.String())
}

// Texts of the KNX master data, version 340. A number without an entry is reserved.
var enumerationTexts20 = map[string]map[uint8]string{
	"20.001": {
		0: "autonomous",
		1: "slave",
		2: "master",
	},
	"20.002": {
		0: "Building in use",
		1: "Building not used",
		2: "Building protection",
	},
	"20.003": {
		0: "occupied",
		1: "standby",
		2: "not occupied",
	},
	"20.004": {
		0: "High",
		1: "Medium",
		2: "Low",
		3: "'void'",
	},
	"20.005": {
		0: "normal",
		1: "presence simulation",
		2: "night round",
	},
	"20.006": {
		0:  "no fault",
		1:  "system and functions of common interest",
		10: "HVAC general FBs",
		11: "HVAC Hot Water Heating",
		12: "HVAC Direct Electrical Heating",
		13: "HVAC Terminal Units",
		14: "HVAC VAC",
		20: "Lighting",
		30: "Security",
		40: "Load Management",
		50: "Shutters and blinds",
	},
	"20.007": {
		1: "simple alarm",
		2: "basic alarm",
		3: "extended alarm",
	},
	"20.008": {
		0: "disabled (PSU/DPSU fixed off)",
		1: "enabled (PSU/DPSU fixed on)",
		2: "auto (PSU/DPSU automatic on/off)",
	},
	"20.011": {
		0:  "no fault",
		1:  "general device fault (e.g. RAM, EEPROM, UI, watchdog, ...)",
		2:  "communication fault",
		3:  "configuration fault",
		4:  "hardware fault",
		5:  "software fault",
		6:  "insufficient non volatile memory",
		7:  "insufficient volatile memory",
		8:  "memory allocation command with size 0 received",
		9:  "CRC-error",
		10: "watchdog reset detected",
		11: "invalid opcode detected",
		12: "general protection fault",
		13: "maximal table length exceeded",
		14: "undefined load command received",
		15: "Group Address Table is not sorted",
		16: "invalid connection number (TSAP)",
		17: "invalid Group Object number (ASAP)",
		18: "Group Object Type exceeds (PID_MAX_APDU_LENGTH - 2)",
	},
	"20.012": {
		0: "no fault",
		1: "sensor fault",
		2: "process fault / controller fault",
		3: "actuator fault",
		4: "other fault",
	},
	"20.013": {
		0:  "not active",
		1:  "1 s",
		2:  "2 s",
		3:  "3 s",
		4:  "5 s",
		5:  "10 s",
		6:  "15 s",
		7:  "20 s",
		8:  "30 s",
		9:  "45 s",
		10: "1 min",
		11: "1,25 min",
		12: "1,5 min",
		13: "2 min",
		14: "2,5 min",
		15: "3 min",
		16: "5 min",
		17: "15 min",
		18: "20 min",
		19: "30 min",
		20: "1 h",
		21: "2 h",
		22: "3 h",
		23: "5 h",
		24: "12 h",
		25: "24 h",
	},
	"20.014": {
		0:  "calm (no wind)",
		1:  "light air",
		2:  "light breeze",
		3:  "gentle brezze",
		4:  "moderate breeze",
		5:  "fresh breeze",
		6:  "strong breeze",
		7:  "near gale / moderate gale",
		8:  "fresh gale",
		9:  "strong gale",
		10: "whole gale / storm",
		11: "violent storm",
		12: "hurricane",
	},
	"20.017": {
		0: "inactive",
		1: "digital input not inverted",
		2: "digital input inverted",
		3: "analog input -> 0% to 100%",
		4: "temperature sensor input",
	},
	"20.020": {
		1: "SensorConnection",
		2: "ControllerConnection",
	},
	"20.021": {
		0:   "Cloudless",
		1:   "Sunny",
		2:   "Sunshiny",
		3:   "Lightly cloudy",
		4:   "Scattered clouds",
		5:   "Cloudy",
		8:   "Overcast",
		9:   "Sky obstructed from view",
		255: "reserved",
	},
	"20.022": {
		0:   "do not send",
		1:   "send always",
		2:   "send if value changed during powerdown",
		255: "reserved",
	},
	"20.100": {
		0: "auto",
		1: "oil",
		2: "gas",
		3: "solid state fuel",
	},
	"20.101": {
		0: "reserved",
		1: "1 stage",
		2: "2 stage",
		3: "modulating",
	},
	"20.103": {
		0: "Auto",
		1: "LegioProtect",
		2: "Normal",
		3: "Reduced",
		4: "Off/FrostProtect",
	},
	"20.104": {
		0: "None",
		1: "Shift load priority",
		2: "Absolut load priority",
	},
	"20.106": {
		0: "Normal",
		1: "EmergPressure",
		2: "EmergDepressure",
		3: "EmeergPurge",
		4: "EmergShutdown",
		5: "EmergFire",
	},
	"20.107": {
		0: "Auto",
		1: "CoolingOnly",
		2: "HeatingOnly",
	},
	"20.108": {
		1: "Heat stage A for normal heating",
		2: "Heat stage B for heating with two stages (A + B)",
		3: "Cool stage A for normal cooling",
		4: "Cool stage B for cooling with two stages (A + B)",
		5: "Heat/Cool for changeover applications",
	},
	"20.109": {
		1: "Fresh air, e.g. for fancoils",
		2: "Supply air, e.g. for VAV",
		3: "Extract air, e.g. for VAV",
		4: "Extract air, e.g. for VAV",
	},
	"20.110": {
		1: "Heat Stage A On/Off",
		2: "Heat Stage A Proportional",
		3: "Heat Stage B Proportional",
	},
	"20.111": {
		0: "not running",
		1: "permanently running",
		2: "running in intervals",
	},
	"20.112": {
		0: "autonomous",
		1: "master",
		2: "slave",
	},
	"20.113": {
		0: "normal setpoint",
		1: "alternative setpoint",
		2: "building protection setpoint",
	},
	"20.114": {
		0:   "other device",
		1:   "oil meter",
		2:   "electricity meter",
		3:   "gas device",
		4:   "heat meter",
		5:   "steam meter",
		6:   "warm water meter",
		7:   "water meter",
		8:   "heat cost allocator",
		9:   "reserved",
		10:  "cooling load meter (outlet)",
		11:  "cooling load meter (inlet)",
		12:  "heat (inlet)",
		13:  "heat and cool",
		32:  "breaker (electricity)",
		33:  "valve (gas or water)",
		40:  "waste water meter",
		41:  "garbage",
		255: "void decice type",
	},
	"20.115": {
		0:   "inactive",
		1:   "humidification",
		2:   "dehumidification",
		3:   "reserved",
		255: "reserved",
	},
	"20.116": {
		0: "disabled",
		1: "enable stage A",
		2: "enable stage B",
		3: "enable both stages",
	},
	"20.120": {
		1: "Air Damper",
		2: "VAV",
	},
	"20.121": {
		0: "Backup Value",
		1: "Keep Last State",
	},
	"20.122": {
		0: "Position unchanged",
		1: "Single close",
		2: "Single open",
	},
	"20.600": {
		0: "off",
		1: "on",
		2: "no change",
		3: "value according additional parameter",
		4: "memory function value",
		5: "updated value",
		6: "value before locking",
	},
	"20.601": {
		0: "off",
		1: "on",
		2: "no change",
		3: "value according additional parameter",
		4: "last (value before bus power down)",
	},
	"20.602": {
		0:  "0 s (no fade)",
		1:  "0,7 s",
		2:  "1,0 s",
		3:  "1,4 s",
		4:  "2,0 s",
		5:  "2,8 s",
		6:  "4,0 s",
		7:  "5,7 s",
		8:  "8,0 s",
		9:  "11,3 s",
		10: "16,0 s",
		11: "22,6 s",
		12: "32,0 s",
		13: "45,3 s",
		14: "64,0 s",
		15: "90,5 s",
	},
	"20.603": {
		0: "BlinkingDisabled",
		1: "WithoutAcknowledge",
		2: "BlinkingWithAcknowledge",
	},
	"20.604": {
		0: "automatic light control",
		1: "manual light control",
	},
	"20.605": {
		1: "one PB/binary input mode",
		2: "two PBs/binary inputs mode",
	},
	"20.606": {
		0: "inactive (no message sent)",
		1: "SwitchOff message sent",
		2: "SwitchOn message sent",
		3: "inverse value of InfoOnOff is sent",
	},
	"20.607": {
		1: "one PB/binary input; SwitchOnOff inverts on each transmission",
		2: "one PB/binary input, On / DimUp message sent",
		3: "one PB/binary input, Off / DimDown message sent",
		4: "two PBs/binary inputs mode",
	},
	"20.608": {
		0: "last actual value",
		1: "value according additional parameter",
		2: "last received absolute setvalue",
	},
	"20.609": {
		0:   "automatic",
		1:   "leading edge (inductive load)",
		2:   "trailing edge (capacitive load)",
		3:   "switch mode only (non-dimmable load)",
		4:   "automatic once",
		5:   "CFL, leading",
		6:   "CFL, trailing",
		7:   "LED, leading",
		8:   "LED, trailing",
		255: "reserved",
	},
	"20.610": {
		0:   "undefined",
		1:   "leading edge (inductive load)",
		2:   "trailing edge (capacitive load)",
		3:   "detection not possible or error",
		4:   "calibration pending, waiting on trigger",
		5:   "CFL, leading",
		6:   "CFL, trailing",
		7:   "LED, leading",
		8:   "LED, trailing",
		255: "detection not possible or error",
	},
	"20.611": {
		1: "Start Function Test (FT)",
		2: "Start Duration Test (DT)",
		3: "Start Partial Duration Test",
		4: "Stop Test",
		5: "Reset Function Test Done Flag",
		6: "Reset Duration Test Done",
	},
	"20.612": {
		0: "Restore Factory Default Settings",
		1: "Go Rest Mode",
		2: "Go Inhibit Mode",
		3: "Re-Light/Reset Inhibit",
		4: "Reset Lamp time",
	},
	"20.613": {
		0: "Reserved, no effect",
		1: "Request Converter Status",
		2: "Request Cconverter Test Result",
		3: "Request Battery Info",
		4: "Request Converter FT Info",
		5: "Request Converter DT Info",
		6: "Request Converter PDT Info",
		7: "Request Converter Info",
		8: "Request Converter Info Fix",
	},
	"20.801": {
		0: "up",
		1: "down",
		2: "no change",
		3: "value according additional parameter",
		4: "stop",
	},
	"20.802": {
		0: "up",
		1: "down",
		2: "no change",
		3: "value according additional parameter",
		4: "stop",
		5: "updated value",
		6: "value before locking",
	},
	"20.803": {
		1: "one push button/binary input",
		2: "one push button/binary input, MoveUp / StepUp message sent",
		3: "one push button/binary input, MoveDown / StepDown message sent",
		4: "two push buttons/binary inputs mode",
	},
	"20.804": {
		0: "Automatic Control",
		1: "Manual Control",
	},
	"20.1000": {
		0:   "Data Link Layer",
		1:   "Data Link Layer Busmonitor",
		2:   "Data Link Layer Raw Frames",
		6:   "cEMI Transport Layer",
		255: "No Layer",
	},
	"20.1001": {
		1: "PL medium Domain Address",
		2: "RF Control Octet and Serial Number or DoA",
		3: "Busmonitor Error Flags",
		4: "Relative timestamp",
		5: "Time delay",
		6: "Extended Relative Timestamp",
		7: "BiBat information",
	},
	"20.1002": {
		0: "asynchronous",
		1: "asynchronous + BiBat Master",
		2: "asynchronous + BiBat Slave",
	},
	"20.1003": {
		0: "no filtering, all supported received frames shall be passed to the cEMI client using L_Data.ind",
		1: "filtering by Domain Address",
		2: "filtering by KNX Serial Number table",
		3: "filtering by Domain Address and by Serial Number",
	},
	"20.1217": {
		0: "DP deactivated",
		1: "blocking for max 2 h",
		2: "normal",
		3: "boost",
		4: "kick in",
		5: "Off",
		6: "Grid supporting mode",
	},
	"20.1219": {
		0: "Standby",
		1: "Vehicle detected",
		2: "Ready charging",
		3: "Charging with ventilation",
		4: "Finished",
		5: "Reserved",
		6: "unavailable",
		7: "ERROR",
		8: "Suspended_EV_SE",
		9: "Suspended_EV",
	},
	"20.1220": {
		0: "Charging",
		1: "EVConnected",
		2: "SuspendedEV",
		3: "SuspendedEVSE",
		4: "Idle",
		5: "Available",
		6: "Occupied",
		7: "Reserved",
		8: "Unavailable",
		9: "Faulted",
	},
	"20.1221": {
		0: "Connector Lock Failure",
		1: "EV Communication Error",
		2: "Ground Failure",
		3: "High Temperature",
		4: "internal Error",
		5: "Local List Conflict",
		6: "NoError",
	},
}

func TestDPT_20_Enumerations(t *testing.T) {
	for _, name := range slices.Sorted(maps.Keys(enumerationTexts20)) {
		t.Run(name, datapointSpec{
			name: name,
			kind: reflect.Uint8,
			unit: "",
			examples: []datapointExample{
				{uint8(255), []byte{0, 0xFF}, enumerationText20(name, 255)},
			},
		}.check)
	}
}

func TestDPT_20_Enumerations_String(t *testing.T) {
	for _, name := range slices.Sorted(maps.Keys(enumerationTexts20)) {
		t.Run(name, func(t *testing.T) {
			var wrong []string
			for number := range 256 {
				got := datapointOf(t, name, uint8(number)).String()
				if want := enumerationText20(name, uint8(number)); got != want {
					wrong = append(wrong, fmt.Sprintf("%d: got %q, want %q", number, got, want))
				}
			}

			assert.Empty(t, wrong)
		})
	}
}

func TestDPT_20_Enumerations_KeepEveryNumber(t *testing.T) {
	for _, name := range slices.Sorted(maps.Keys(enumerationTexts20)) {
		t.Run(name, func(t *testing.T) {
			var wrong []string
			for number := range 256 {
				data := []byte{0, uint8(number)}
				d := produceDatapoint(t, name)
				err := d.Unpack(data)
				value := datapointNumber(d, reflect.TypeFor[uint8]())
				if packed := d.Pack(); err != nil || value != uint8(number) || !slices.Equal(packed, data) {
					wrong = append(wrong, fmt.Sprintf("%d: error %v, value %v, packed % X", number, err, value, packed))
				}
			}

			assert.Empty(t, wrong)
		})
	}
}

func enumerationText20(name string, number uint8) string {
	if text, ok := enumerationTexts20[name][number]; ok {
		return text
	}

	return "reserved"
}
