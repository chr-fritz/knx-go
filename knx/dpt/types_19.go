// Copyright 2026 Christian Fritz.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"fmt"
	"time"
)

// DPT_19001 represents DPT 19.001 / DateTime.
// Weekday is NOT a golang Weekday, but a KNX Day [0,...,7].
// It may be 0, indicating "any day". Hour 24 is only valid as 24:00:00.
type DPT_19001 struct {
	Year           uint16
	Month          uint8
	Day            uint8
	Weekday        uint8
	Hour           uint8
	Minutes        uint8
	Seconds        uint8
	Fault          bool
	WorkingDay     bool
	NoWorkingDay   bool
	NoYear         bool
	NoDate         bool
	NoWeekday      bool
	NoTime         bool
	SummerTime     bool
	ExternalSync   bool
	ReliableSource bool
}

func (d DPT_19001) Pack() []byte {
	if !d.IsValid() {
		return make([]byte, 9)
	}

	return []byte{
		0,
		uint8(d.Year - 1900),
		d.Month & 0xF,
		d.Day & 0x1F,
		d.Weekday<<5 | d.Hour&0x1F,
		d.Minutes & 0x3F,
		d.Seconds & 0x3F,
		packB4([4]bool{d.NoYear, d.NoWorkingDay, d.WorkingDay, d.Fault})<<4 |
			packB4([4]bool{d.SummerTime, d.NoTime, d.NoWeekday, d.NoDate}),
		packB2([2]bool{d.ReliableSource, d.ExternalSync}) << 6,
	}
}

func (d *DPT_19001) Unpack(data []byte) error {
	if len(data) != 9 {
		return ErrInvalidLength
	}

	*d = DPT_19001{
		Year:           uint16(data[1]) + 1900,
		Month:          data[2] & 0xF,
		Day:            data[3] & 0x1F,
		Weekday:        data[4] >> 5,
		Hour:           data[4] & 0x1F,
		Minutes:        data[5] & 0x3F,
		Seconds:        data[6] & 0x3F,
		Fault:          data[7]&0x80 != 0,
		WorkingDay:     data[7]&0x40 != 0,
		NoWorkingDay:   data[7]&0x20 != 0,
		NoYear:         data[7]&0x10 != 0,
		NoDate:         data[7]&0x08 != 0,
		NoWeekday:      data[7]&0x04 != 0,
		NoTime:         data[7]&0x02 != 0,
		SummerTime:     data[7]&0x01 != 0,
		ExternalSync:   data[8]&0x80 != 0,
		ReliableSource: data[8]&0x40 != 0,
	}

	if !d.IsValid() {
		return fmt.Errorf("payload is out of range")
	}

	return nil
}

func (d DPT_19001) Unit() string {
	return ""
}

// IsValid does not check the parts that are flagged as absent.
func (d DPT_19001) IsValid() bool {
	return (d.NoYear || d.isYearValid()) &&
		(d.NoDate || d.isDateValid()) &&
		(d.NoWeekday || d.Weekday <= 7) &&
		(d.NoTime || d.isTimeValid())
}

func (d DPT_19001) isYearValid() bool {
	return d.Year >= 1900 && d.Year <= 2155
}

func (d DPT_19001) isDateValid() bool {
	year := int(d.Year)
	if d.NoYear {
		year = 2000 // a leap year, so 29 February is accepted
	}

	tm := time.Date(year, time.Month(d.Month), int(d.Day), 0, 0, 0, 0, time.UTC)
	return tm.Month() == time.Month(d.Month) && tm.Day() == int(d.Day)
}

func (d DPT_19001) isTimeValid() bool {
	if d.Hour == 24 {
		return d.Minutes == 0 && d.Seconds == 0
	}
	return d.Hour <= 23 && d.Minutes <= 59 && d.Seconds <= 59
}

func (d DPT_19001) String() string {
	date := fmt.Sprintf("%04d-%02d-%02d", d.Year, d.Month, d.Day)
	timeOfDay := fmt.Sprintf("%02d:%02d:%02d", d.Hour, d.Minutes, d.Seconds)
	if d.NoWeekday || d.Weekday == 0 || d.Weekday > 7 {
		return date + " " + timeOfDay
	}
	return fmt.Sprintf("%s %s %s", date, time.Weekday(d.Weekday%7), timeOfDay)
}
