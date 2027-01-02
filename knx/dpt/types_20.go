// Copyright 2022 Dominik Dumont.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

// The texts are verbatim from the KNX master data version 340, including its typos.
func enumerationText(texts map[uint8]string, number uint8) string {
	if text, ok := texts[number]; ok {
		return text
	}

	return "reserved"
}

// DPT_20001 represents DPT 20.001 / SCLOMode.
type DPT_20001 uint8

var textsDPT_20001 = map[uint8]string{
	0: "autonomous",
	1: "slave",
	2: "master",
}

func (d DPT_20001) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20001) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20001) Unit() string {
	return ""
}

func (d DPT_20001) String() string {
	return enumerationText(textsDPT_20001, uint8(d))
}

// DPT_20002 represents DPT 20.002 / BuildingMode.
type DPT_20002 uint8

var textsDPT_20002 = map[uint8]string{
	0: "Building in use",
	1: "Building not used",
	2: "Building protection",
}

func (d DPT_20002) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20002) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20002) Unit() string {
	return ""
}

func (d DPT_20002) String() string {
	return enumerationText(textsDPT_20002, uint8(d))
}

// DPT_20003 represents DPT 20.003 / OccMode.
type DPT_20003 uint8

var textsDPT_20003 = map[uint8]string{
	0: "occupied",
	1: "standby",
	2: "not occupied",
}

func (d DPT_20003) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20003) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20003) Unit() string {
	return ""
}

func (d DPT_20003) String() string {
	return enumerationText(textsDPT_20003, uint8(d))
}

// DPT_20004 represents DPT 20.004 / Priority.
type DPT_20004 uint8

var textsDPT_20004 = map[uint8]string{
	0: "High",
	1: "Medium",
	2: "Low",
	3: "'void'",
}

func (d DPT_20004) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20004) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20004) Unit() string {
	return ""
}

func (d DPT_20004) String() string {
	return enumerationText(textsDPT_20004, uint8(d))
}

// DPT_20005 represents DPT 20.005 / LightApplicationMode.
type DPT_20005 uint8

var textsDPT_20005 = map[uint8]string{
	0: "normal",
	1: "presence simulation",
	2: "night round",
}

func (d DPT_20005) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20005) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20005) Unit() string {
	return ""
}

func (d DPT_20005) String() string {
	return enumerationText(textsDPT_20005, uint8(d))
}

// DPT_20006 represents DPT 20.006 / ApplicationArea.
type DPT_20006 uint8

var textsDPT_20006 = map[uint8]string{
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
}

func (d DPT_20006) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20006) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20006) Unit() string {
	return ""
}

func (d DPT_20006) String() string {
	return enumerationText(textsDPT_20006, uint8(d))
}

// DPT_20007 represents DPT 20.007 / AlarmClassType.
type DPT_20007 uint8

var textsDPT_20007 = map[uint8]string{
	1: "simple alarm",
	2: "basic alarm",
	3: "extended alarm",
}

func (d DPT_20007) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20007) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20007) Unit() string {
	return ""
}

func (d DPT_20007) String() string {
	return enumerationText(textsDPT_20007, uint8(d))
}

// DPT_20008 represents DPT 20.008 / PSUMode.
type DPT_20008 uint8

var textsDPT_20008 = map[uint8]string{
	0: "disabled (PSU/DPSU fixed off)",
	1: "enabled (PSU/DPSU fixed on)",
	2: "auto (PSU/DPSU automatic on/off)",
}

func (d DPT_20008) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20008) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20008) Unit() string {
	return ""
}

func (d DPT_20008) String() string {
	return enumerationText(textsDPT_20008, uint8(d))
}

// DPT_20011 represents DPT 20.011 / ErrorClass_System.
type DPT_20011 uint8

var textsDPT_20011 = map[uint8]string{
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
}

func (d DPT_20011) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20011) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20011) Unit() string {
	return ""
}

func (d DPT_20011) String() string {
	return enumerationText(textsDPT_20011, uint8(d))
}

// DPT_20012 represents DPT 20.012 / ErrorClass_HVAC.
type DPT_20012 uint8

var textsDPT_20012 = map[uint8]string{
	0: "no fault",
	1: "sensor fault",
	2: "process fault / controller fault",
	3: "actuator fault",
	4: "other fault",
}

func (d DPT_20012) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20012) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20012) Unit() string {
	return ""
}

func (d DPT_20012) String() string {
	return enumerationText(textsDPT_20012, uint8(d))
}

// DPT_20013 represents DPT 20.013 / Time_Delay.
type DPT_20013 uint8

var textsDPT_20013 = map[uint8]string{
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
}

func (d DPT_20013) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20013) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20013) Unit() string {
	return ""
}

func (d DPT_20013) String() string {
	return enumerationText(textsDPT_20013, uint8(d))
}

// DPT_20014 represents DPT 20.014 / Beaufort_Wind_Force_Scale.
type DPT_20014 uint8

var textsDPT_20014 = map[uint8]string{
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
}

func (d DPT_20014) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20014) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20014) Unit() string {
	return ""
}

func (d DPT_20014) String() string {
	return enumerationText(textsDPT_20014, uint8(d))
}

// DPT_20017 represents DPT 20.017 / SensorSelect.
type DPT_20017 uint8

var textsDPT_20017 = map[uint8]string{
	0: "inactive",
	1: "digital input not inverted",
	2: "digital input inverted",
	3: "analog input -> 0% to 100%",
	4: "temperature sensor input",
}

func (d DPT_20017) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20017) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20017) Unit() string {
	return ""
}

func (d DPT_20017) String() string {
	return enumerationText(textsDPT_20017, uint8(d))
}

// DPT_20020 represents DPT 20.020 / ActuatorConnectType.
type DPT_20020 uint8

var textsDPT_20020 = map[uint8]string{
	1: "SensorConnection",
	2: "ControllerConnection",
}

func (d DPT_20020) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20020) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20020) Unit() string {
	return ""
}

func (d DPT_20020) String() string {
	return enumerationText(textsDPT_20020, uint8(d))
}

// DPT_20021 represents DPT 20.021 / Cloud_Cover.
type DPT_20021 uint8

var textsDPT_20021 = map[uint8]string{
	0:   "Cloudless",
	1:   "Sunny",
	2:   "Sunshiny",
	3:   "Lightly cloudy",
	4:   "Scattered clouds",
	5:   "Cloudy",
	8:   "Overcast",
	9:   "Sky obstructed from view",
	255: "reserved",
}

func (d DPT_20021) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20021) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20021) Unit() string {
	return ""
}

func (d DPT_20021) String() string {
	return enumerationText(textsDPT_20021, uint8(d))
}

// DPT_20022 represents DPT 20.022 / PowerReturnMode.
type DPT_20022 uint8

var textsDPT_20022 = map[uint8]string{
	0:   "do not send",
	1:   "send always",
	2:   "send if value changed during powerdown",
	255: "reserved",
}

func (d DPT_20022) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20022) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20022) Unit() string {
	return ""
}

func (d DPT_20022) String() string {
	return enumerationText(textsDPT_20022, uint8(d))
}

// DPT_20100 represents DPT 20.100 / FuelType.
type DPT_20100 uint8

var textsDPT_20100 = map[uint8]string{
	0: "auto",
	1: "oil",
	2: "gas",
	3: "solid state fuel",
}

func (d DPT_20100) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20100) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20100) Unit() string {
	return ""
}

func (d DPT_20100) String() string {
	return enumerationText(textsDPT_20100, uint8(d))
}

// DPT_20101 represents DPT 20.101 / BurnerType.
type DPT_20101 uint8

var textsDPT_20101 = map[uint8]string{
	0: "reserved",
	1: "1 stage",
	2: "2 stage",
	3: "modulating",
}

func (d DPT_20101) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20101) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20101) Unit() string {
	return ""
}

func (d DPT_20101) String() string {
	return enumerationText(textsDPT_20101, uint8(d))
}

const (
	HVACMode_Auto DPT_20102 = iota
	HVACMode_Comfort
	HVACMode_Standby
	HVACMode_Economy
	HVACMode_BuildingProtection
)

// DPT_20102 represents DPT 20.102 / HVAC Mode.
type DPT_20102 uint8

func (d DPT_20102) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20102) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20102) Unit() string {
	return ""
}

func (d DPT_20102) String() string {
	switch d {
	case HVACMode_Auto:
		return "Auto"
	case HVACMode_Comfort:
		return "Comfort"
	case HVACMode_Standby:
		return "Standby"
	case HVACMode_Economy:
		return "Economy"
	case HVACMode_BuildingProtection:
		return "Building Protection"
	default:
		return "reserved"
	}
}

// DPT_20103 represents DPT 20.103 / DHWMode.
type DPT_20103 uint8

var textsDPT_20103 = map[uint8]string{
	0: "Auto",
	1: "LegioProtect",
	2: "Normal",
	3: "Reduced",
	4: "Off/FrostProtect",
}

func (d DPT_20103) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20103) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20103) Unit() string {
	return ""
}

func (d DPT_20103) String() string {
	return enumerationText(textsDPT_20103, uint8(d))
}

// DPT_20104 represents DPT 20.104 / LoadPriority.
type DPT_20104 uint8

var textsDPT_20104 = map[uint8]string{
	0: "None",
	1: "Shift load priority",
	2: "Absolut load priority",
}

func (d DPT_20104) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20104) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20104) Unit() string {
	return ""
}

func (d DPT_20104) String() string {
	return enumerationText(textsDPT_20104, uint8(d))
}

// DPT_20105 represents DPT 20.105 / HVACContrMode.
type DPT_20105 uint8

func (d DPT_20105) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20105) Unpack(data []byte) error {
	var value uint8

	if err := unpackU8(data, &value); err != nil {
		return err
	}

	*d = DPT_20105(value)
	return nil
}

func (d DPT_20105) Unit() string {
	return ""
}

func (d DPT_20105) String() string {
	switch d {
	case 0:
		return "Auto"
	case 1:
		return "Heat"
	case 2:
		return "Morning Warmup"
	case 3:
		return "Cool"
	case 4:
		return "Night Purge"
	case 5:
		return "Precool"
	case 6:
		return "Off"
	case 7:
		return "Test"
	case 8:
		return "Emergency Heat"
	case 9:
		return "Fan only"
	case 10:
		return "Free Cool"
	case 11:
		return "Ice"
	case 12:
		return "Maximum Heating Mode"
	case 13:
		return "Economic Heat/Cool Mode"
	case 14:
		return "Dehumidification"
	case 15:
		return "Calibration Mode"
	case 16:
		return "Emergency Cool Mode"
	case 17:
		return "Emergency Steam Mode"
	case 20:
		return "NoDem"
	}
	return "reserved"
}

// DPT_20106 represents DPT 20.106 / HVACEmergMode.
type DPT_20106 uint8

var textsDPT_20106 = map[uint8]string{
	0: "Normal",
	1: "EmergPressure",
	2: "EmergDepressure",
	3: "EmeergPurge",
	4: "EmergShutdown",
	5: "EmergFire",
}

func (d DPT_20106) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20106) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20106) Unit() string {
	return ""
}

func (d DPT_20106) String() string {
	return enumerationText(textsDPT_20106, uint8(d))
}

// DPT_20107 represents DPT 20.107 / ChangeoverMode.
type DPT_20107 uint8

var textsDPT_20107 = map[uint8]string{
	0: "Auto",
	1: "CoolingOnly",
	2: "HeatingOnly",
}

func (d DPT_20107) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20107) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20107) Unit() string {
	return ""
}

func (d DPT_20107) String() string {
	return enumerationText(textsDPT_20107, uint8(d))
}

// DPT_20108 represents DPT 20.108 / ValveMode.
type DPT_20108 uint8

var textsDPT_20108 = map[uint8]string{
	1: "Heat stage A for normal heating",
	2: "Heat stage B for heating with two stages (A + B)",
	3: "Cool stage A for normal cooling",
	4: "Cool stage B for cooling with two stages (A + B)",
	5: "Heat/Cool for changeover applications",
}

func (d DPT_20108) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20108) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20108) Unit() string {
	return ""
}

func (d DPT_20108) String() string {
	return enumerationText(textsDPT_20108, uint8(d))
}

// DPT_20109 represents DPT 20.109 / DamperMode.
type DPT_20109 uint8

var textsDPT_20109 = map[uint8]string{
	1: "Fresh air, e.g. for fancoils",
	2: "Supply air, e.g. for VAV",
	3: "Extract air, e.g. for VAV",
	4: "Extract air, e.g. for VAV",
}

func (d DPT_20109) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20109) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20109) Unit() string {
	return ""
}

func (d DPT_20109) String() string {
	return enumerationText(textsDPT_20109, uint8(d))
}

// DPT_20110 represents DPT 20.110 / HeaterMode.
type DPT_20110 uint8

var textsDPT_20110 = map[uint8]string{
	1: "Heat Stage A On/Off",
	2: "Heat Stage A Proportional",
	3: "Heat Stage B Proportional",
}

func (d DPT_20110) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20110) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20110) Unit() string {
	return ""
}

func (d DPT_20110) String() string {
	return enumerationText(textsDPT_20110, uint8(d))
}

// DPT_20111 represents DPT 20.111 / FanMode.
type DPT_20111 uint8

var textsDPT_20111 = map[uint8]string{
	0: "not running",
	1: "permanently running",
	2: "running in intervals",
}

func (d DPT_20111) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20111) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20111) Unit() string {
	return ""
}

func (d DPT_20111) String() string {
	return enumerationText(textsDPT_20111, uint8(d))
}

// DPT_20112 represents DPT 20.112 / MasterSlaveMode.
type DPT_20112 uint8

var textsDPT_20112 = map[uint8]string{
	0: "autonomous",
	1: "master",
	2: "slave",
}

func (d DPT_20112) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20112) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20112) Unit() string {
	return ""
}

func (d DPT_20112) String() string {
	return enumerationText(textsDPT_20112, uint8(d))
}

// DPT_20113 represents DPT 20.113 / StatusRoomSetp.
type DPT_20113 uint8

var textsDPT_20113 = map[uint8]string{
	0: "normal setpoint",
	1: "alternative setpoint",
	2: "building protection setpoint",
}

func (d DPT_20113) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20113) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20113) Unit() string {
	return ""
}

func (d DPT_20113) String() string {
	return enumerationText(textsDPT_20113, uint8(d))
}

// DPT_20114 represents DPT 20.114 / Metering_DeviceType.
type DPT_20114 uint8

var textsDPT_20114 = map[uint8]string{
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
}

func (d DPT_20114) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20114) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20114) Unit() string {
	return ""
}

func (d DPT_20114) String() string {
	return enumerationText(textsDPT_20114, uint8(d))
}

// DPT_20115 represents DPT 20.115 / HumDehumMode.
type DPT_20115 uint8

var textsDPT_20115 = map[uint8]string{
	0:   "inactive",
	1:   "humidification",
	2:   "dehumidification",
	3:   "reserved",
	255: "reserved",
}

func (d DPT_20115) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20115) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20115) Unit() string {
	return ""
}

func (d DPT_20115) String() string {
	return enumerationText(textsDPT_20115, uint8(d))
}

// DPT_20116 represents DPT 20.116 / EnableHCStage.
type DPT_20116 uint8

var textsDPT_20116 = map[uint8]string{
	0: "disabled",
	1: "enable stage A",
	2: "enable stage B",
	3: "enable both stages",
}

func (d DPT_20116) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20116) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20116) Unit() string {
	return ""
}

func (d DPT_20116) String() string {
	return enumerationText(textsDPT_20116, uint8(d))
}

// DPT_20120 represents DPT 20.120 / ADAType.
type DPT_20120 uint8

var textsDPT_20120 = map[uint8]string{
	1: "Air Damper",
	2: "VAV",
}

func (d DPT_20120) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20120) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20120) Unit() string {
	return ""
}

func (d DPT_20120) String() string {
	return enumerationText(textsDPT_20120, uint8(d))
}

// DPT_20121 represents DPT 20.121 / BackupMode.
type DPT_20121 uint8

var textsDPT_20121 = map[uint8]string{
	0: "Backup Value",
	1: "Keep Last State",
}

func (d DPT_20121) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20121) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20121) Unit() string {
	return ""
}

func (d DPT_20121) String() string {
	return enumerationText(textsDPT_20121, uint8(d))
}

// DPT_20122 represents DPT 20.122 / StartSynchronization.
type DPT_20122 uint8

var textsDPT_20122 = map[uint8]string{
	0: "Position unchanged",
	1: "Single close",
	2: "Single open",
}

func (d DPT_20122) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20122) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20122) Unit() string {
	return ""
}

func (d DPT_20122) String() string {
	return enumerationText(textsDPT_20122, uint8(d))
}

// DPT_20600 represents DPT 20.600 / Behaviour_Lock_Unlock.
type DPT_20600 uint8

var textsDPT_20600 = map[uint8]string{
	0: "off",
	1: "on",
	2: "no change",
	3: "value according additional parameter",
	4: "memory function value",
	5: "updated value",
	6: "value before locking",
}

func (d DPT_20600) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20600) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20600) Unit() string {
	return ""
}

func (d DPT_20600) String() string {
	return enumerationText(textsDPT_20600, uint8(d))
}

// DPT_20601 represents DPT 20.601 / Behaviour_Bus_Power_Up_Down.
type DPT_20601 uint8

var textsDPT_20601 = map[uint8]string{
	0: "off",
	1: "on",
	2: "no change",
	3: "value according additional parameter",
	4: "last (value before bus power down)",
}

func (d DPT_20601) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20601) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20601) Unit() string {
	return ""
}

func (d DPT_20601) String() string {
	return enumerationText(textsDPT_20601, uint8(d))
}

// DPT_20602 represents DPT 20.602 / DALI_Fade_Time.
type DPT_20602 uint8

var textsDPT_20602 = map[uint8]string{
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
}

func (d DPT_20602) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20602) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20602) Unit() string {
	return ""
}

func (d DPT_20602) String() string {
	return enumerationText(textsDPT_20602, uint8(d))
}

// DPT_20603 represents DPT 20.603 / BlinkingMode.
type DPT_20603 uint8

var textsDPT_20603 = map[uint8]string{
	0: "BlinkingDisabled",
	1: "WithoutAcknowledge",
	2: "BlinkingWithAcknowledge",
}

func (d DPT_20603) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20603) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20603) Unit() string {
	return ""
}

func (d DPT_20603) String() string {
	return enumerationText(textsDPT_20603, uint8(d))
}

// DPT_20604 represents DPT 20.604 / LightControlMode.
type DPT_20604 uint8

var textsDPT_20604 = map[uint8]string{
	0: "automatic light control",
	1: "manual light control",
}

func (d DPT_20604) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20604) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20604) Unit() string {
	return ""
}

func (d DPT_20604) String() string {
	return enumerationText(textsDPT_20604, uint8(d))
}

// DPT_20605 represents DPT 20.605 / SwitchPBModel.
type DPT_20605 uint8

var textsDPT_20605 = map[uint8]string{
	1: "one PB/binary input mode",
	2: "two PBs/binary inputs mode",
}

func (d DPT_20605) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20605) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20605) Unit() string {
	return ""
}

func (d DPT_20605) String() string {
	return enumerationText(textsDPT_20605, uint8(d))
}

// DPT_20606 represents DPT 20.606 / PBAction.
type DPT_20606 uint8

var textsDPT_20606 = map[uint8]string{
	0: "inactive (no message sent)",
	1: "SwitchOff message sent",
	2: "SwitchOn message sent",
	3: "inverse value of InfoOnOff is sent",
}

func (d DPT_20606) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20606) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20606) Unit() string {
	return ""
}

func (d DPT_20606) String() string {
	return enumerationText(textsDPT_20606, uint8(d))
}

// DPT_20607 represents DPT 20.607 / DimmPBModel.
type DPT_20607 uint8

var textsDPT_20607 = map[uint8]string{
	1: "one PB/binary input; SwitchOnOff inverts on each transmission",
	2: "one PB/binary input, On / DimUp message sent",
	3: "one PB/binary input, Off / DimDown message sent",
	4: "two PBs/binary inputs mode",
}

func (d DPT_20607) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20607) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20607) Unit() string {
	return ""
}

func (d DPT_20607) String() string {
	return enumerationText(textsDPT_20607, uint8(d))
}

// DPT_20608 represents DPT 20.608 / SwitchOnMode.
type DPT_20608 uint8

var textsDPT_20608 = map[uint8]string{
	0: "last actual value",
	1: "value according additional parameter",
	2: "last received absolute setvalue",
}

func (d DPT_20608) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20608) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20608) Unit() string {
	return ""
}

func (d DPT_20608) String() string {
	return enumerationText(textsDPT_20608, uint8(d))
}

// DPT_20609 represents DPT 20.609 / LoadTypeSet.
type DPT_20609 uint8

var textsDPT_20609 = map[uint8]string{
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
}

func (d DPT_20609) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20609) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20609) Unit() string {
	return ""
}

func (d DPT_20609) String() string {
	return enumerationText(textsDPT_20609, uint8(d))
}

// DPT_20610 represents DPT 20.610 / LoadTypeDetected.
type DPT_20610 uint8

var textsDPT_20610 = map[uint8]string{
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
}

func (d DPT_20610) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20610) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20610) Unit() string {
	return ""
}

func (d DPT_20610) String() string {
	return enumerationText(textsDPT_20610, uint8(d))
}

// DPT_20611 represents DPT 20.611 / Converter_Test_Control.
type DPT_20611 uint8

var textsDPT_20611 = map[uint8]string{
	1: "Start Function Test (FT)",
	2: "Start Duration Test (DT)",
	3: "Start Partial Duration Test",
	4: "Stop Test",
	5: "Reset Function Test Done Flag",
	6: "Reset Duration Test Done",
}

func (d DPT_20611) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20611) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20611) Unit() string {
	return ""
}

func (d DPT_20611) String() string {
	return enumerationText(textsDPT_20611, uint8(d))
}

// DPT_20612 represents DPT 20.612 / Converter_Control.
type DPT_20612 uint8

var textsDPT_20612 = map[uint8]string{
	0: "Restore Factory Default Settings",
	1: "Go Rest Mode",
	2: "Go Inhibit Mode",
	3: "Re-Light/Reset Inhibit",
	4: "Reset Lamp time",
}

func (d DPT_20612) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20612) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20612) Unit() string {
	return ""
}

func (d DPT_20612) String() string {
	return enumerationText(textsDPT_20612, uint8(d))
}

// DPT_20613 represents DPT 20.613 / Converter_Data_Request.
type DPT_20613 uint8

var textsDPT_20613 = map[uint8]string{
	0: "Reserved, no effect",
	1: "Request Converter Status",
	2: "Request Cconverter Test Result",
	3: "Request Battery Info",
	4: "Request Converter FT Info",
	5: "Request Converter DT Info",
	6: "Request Converter PDT Info",
	7: "Request Converter Info",
	8: "Request Converter Info Fix",
}

func (d DPT_20613) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20613) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20613) Unit() string {
	return ""
}

func (d DPT_20613) String() string {
	return enumerationText(textsDPT_20613, uint8(d))
}

// DPT_20801 represents DPT 20.801 / SABExcept-Behaviour.
type DPT_20801 uint8

var textsDPT_20801 = map[uint8]string{
	0: "up",
	1: "down",
	2: "no change",
	3: "value according additional parameter",
	4: "stop",
}

func (d DPT_20801) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20801) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20801) Unit() string {
	return ""
}

func (d DPT_20801) String() string {
	return enumerationText(textsDPT_20801, uint8(d))
}

// DPT_20802 represents DPT 20.802 / SABBehaviour_Lock_Unlock.
type DPT_20802 uint8

var textsDPT_20802 = map[uint8]string{
	0: "up",
	1: "down",
	2: "no change",
	3: "value according additional parameter",
	4: "stop",
	5: "updated value",
	6: "value before locking",
}

func (d DPT_20802) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20802) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20802) Unit() string {
	return ""
}

func (d DPT_20802) String() string {
	return enumerationText(textsDPT_20802, uint8(d))
}

// DPT_20803 represents DPT 20.803 / SSSBMode.
type DPT_20803 uint8

var textsDPT_20803 = map[uint8]string{
	1: "one push button/binary input",
	2: "one push button/binary input, MoveUp / StepUp message sent",
	3: "one push button/binary input, MoveDown / StepDown message sent",
	4: "two push buttons/binary inputs mode",
}

func (d DPT_20803) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20803) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20803) Unit() string {
	return ""
}

func (d DPT_20803) String() string {
	return enumerationText(textsDPT_20803, uint8(d))
}

// DPT_20804 represents DPT 20.804 / BlindsControlMode.
type DPT_20804 uint8

var textsDPT_20804 = map[uint8]string{
	0: "Automatic Control",
	1: "Manual Control",
}

func (d DPT_20804) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_20804) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_20804) Unit() string {
	return ""
}

func (d DPT_20804) String() string {
	return enumerationText(textsDPT_20804, uint8(d))
}

// DPT_201000 represents DPT 20.1000 / CommMode.
type DPT_201000 uint8

var textsDPT_201000 = map[uint8]string{
	0:   "Data Link Layer",
	1:   "Data Link Layer Busmonitor",
	2:   "Data Link Layer Raw Frames",
	6:   "cEMI Transport Layer",
	255: "No Layer",
}

func (d DPT_201000) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_201000) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_201000) Unit() string {
	return ""
}

func (d DPT_201000) String() string {
	return enumerationText(textsDPT_201000, uint8(d))
}

// DPT_201001 represents DPT 20.1001 / AddInfoTypes.
type DPT_201001 uint8

var textsDPT_201001 = map[uint8]string{
	1: "PL medium Domain Address",
	2: "RF Control Octet and Serial Number or DoA",
	3: "Busmonitor Error Flags",
	4: "Relative timestamp",
	5: "Time delay",
	6: "Extended Relative Timestamp",
	7: "BiBat information",
}

func (d DPT_201001) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_201001) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_201001) Unit() string {
	return ""
}

func (d DPT_201001) String() string {
	return enumerationText(textsDPT_201001, uint8(d))
}

// DPT_201002 represents DPT 20.1002 / RF_ModeSelect.
type DPT_201002 uint8

var textsDPT_201002 = map[uint8]string{
	0: "asynchronous",
	1: "asynchronous + BiBat Master",
	2: "asynchronous + BiBat Slave",
}

func (d DPT_201002) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_201002) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_201002) Unit() string {
	return ""
}

func (d DPT_201002) String() string {
	return enumerationText(textsDPT_201002, uint8(d))
}

// DPT_201003 represents DPT 20.1003 / RF_FilterSelect.
type DPT_201003 uint8

var textsDPT_201003 = map[uint8]string{
	0: "no filtering, all supported received frames shall be passed to the cEMI client using L_Data.ind",
	1: "filtering by Domain Address",
	2: "filtering by KNX Serial Number table",
	3: "filtering by Domain Address and by Serial Number",
}

func (d DPT_201003) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_201003) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_201003) Unit() string {
	return ""
}

func (d DPT_201003) String() string {
	return enumerationText(textsDPT_201003, uint8(d))
}

// DPT_201217 represents DPT 20.1217 / HeatpumpMode.
type DPT_201217 uint8

var textsDPT_201217 = map[uint8]string{
	0: "DP deactivated",
	1: "blocking for max 2 h",
	2: "normal",
	3: "boost",
	4: "kick in",
	5: "Off",
	6: "Grid supporting mode",
}

func (d DPT_201217) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_201217) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_201217) Unit() string {
	return ""
}

func (d DPT_201217) String() string {
	return enumerationText(textsDPT_201217, uint8(d))
}

// DPT_201219 represents DPT 20.1219 / EVSEMode_1.
type DPT_201219 uint8

var textsDPT_201219 = map[uint8]string{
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
}

func (d DPT_201219) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_201219) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_201219) Unit() string {
	return ""
}

func (d DPT_201219) String() string {
	return enumerationText(textsDPT_201219, uint8(d))
}

// DPT_201220 represents DPT 20.1220 / EVSEMode_2.
type DPT_201220 uint8

var textsDPT_201220 = map[uint8]string{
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
}

func (d DPT_201220) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_201220) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_201220) Unit() string {
	return ""
}

func (d DPT_201220) String() string {
	return enumerationText(textsDPT_201220, uint8(d))
}

// DPT_201221 represents DPT 20.1221 / EVSEMode_3.
type DPT_201221 uint8

var textsDPT_201221 = map[uint8]string{
	0: "Connector Lock Failure",
	1: "EV Communication Error",
	2: "Ground Failure",
	3: "High Temperature",
	4: "internal Error",
	5: "Local List Conflict",
	6: "NoError",
}

func (d DPT_201221) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_201221) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_201221) Unit() string {
	return ""
}

func (d DPT_201221) String() string {
	return enumerationText(textsDPT_201221, uint8(d))
}
