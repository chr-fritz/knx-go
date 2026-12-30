// Copyright 2026 Christian Fritz.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Encoded by the KNX integration of Home Assistant, so the bit layout is
// checked against an independent implementation and not only against itself.
var referencePayload19001 = []byte{0, 126, 12, 30, 114, 30, 15, 64, 128}

func referenceValue19001() DPT_19001 {
	return DPT_19001{
		Year: 2026, Month: 12, Day: 30, Weekday: 3,
		Hour: 18, Minutes: 30, Seconds: 15,
		WorkingDay: true, ExternalSync: true,
	}
}

type flagCase19001 struct {
	name  string
	byte7 byte
	byte8 byte
	set   func(d *DPT_19001)
}

func flagCases19001() []flagCase19001 {
	return []flagCase19001{
		{"Fault", 0x80, 0, func(d *DPT_19001) { d.Fault = true }},
		{"WorkingDay", 0x40, 0, func(d *DPT_19001) { d.WorkingDay = true }},
		{"NoWorkingDay", 0x20, 0, func(d *DPT_19001) { d.NoWorkingDay = true }},
		{"NoYear", 0x10, 0, func(d *DPT_19001) { d.NoYear = true }},
		{"NoDate", 0x08, 0, func(d *DPT_19001) { d.NoDate = true }},
		{"NoWeekday", 0x04, 0, func(d *DPT_19001) { d.NoWeekday = true }},
		{"NoTime", 0x02, 0, func(d *DPT_19001) { d.NoTime = true }},
		{"SummerTime", 0x01, 0, func(d *DPT_19001) { d.SummerTime = true }},
		{"ExternalSync", 0, 0x80, func(d *DPT_19001) { d.ExternalSync = true }},
		{"ReliableSource", 0, 0x40, func(d *DPT_19001) { d.ReliableSource = true }},
	}
}

func TestDPT_19001_Registered(t *testing.T) {
	d, ok := Produce("19.001")

	assert.True(t, ok)
	assert.IsType(t, &DPT_19001{}, d)
	assert.Contains(t, ListSupportedTypes(), "19.001")
}

func TestDPT_19001_Unpack(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want DPT_19001
	}{
		{"reference payload", referencePayload19001, referenceValue19001()},
		{"lowest year", []byte{0, 0, 1, 1, 0, 0, 0, 0, 0}, DPT_19001{Year: 1900, Month: 1, Day: 1}},
		{
			"highest values",
			[]byte{0, 255, 12, 31, 0xF7, 59, 59, 0, 0},
			DPT_19001{Year: 2155, Month: 12, Day: 31, Weekday: 7, Hour: 23, Minutes: 59, Seconds: 59},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got DPT_19001

			assert.NoError(t, got.Unpack(tt.data))
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestDPT_19001_Unpack_Flags(t *testing.T) {
	for _, tt := range flagCases19001() {
		t.Run(tt.name, func(t *testing.T) {
			want := DPT_19001{Year: 2026, Month: 12, Day: 30, Weekday: 3, Hour: 18, Minutes: 30, Seconds: 15}
			tt.set(&want)
			var got DPT_19001

			assert.NoError(t, got.Unpack([]byte{0, 126, 12, 30, 114, 30, 15, tt.byte7, tt.byte8}))
			assert.Equal(t, want, got)
		})
	}
}

// A reused value must not keep a flag of the telegram before.
func TestDPT_19001_Unpack_ClearsFlags(t *testing.T) {
	var got DPT_19001

	assert.NoError(t, got.Unpack([]byte{0, 126, 12, 30, 114, 30, 15, 0xFF, 0xC0}))
	assert.NoError(t, got.Unpack(referencePayload19001))
	assert.Equal(t, referenceValue19001(), got)
}

func TestDPT_19001_Pack(t *testing.T) {
	assert.Equal(t, referencePayload19001, referenceValue19001().Pack())
}

func TestDPT_19001_Pack_Flags(t *testing.T) {
	for _, tt := range flagCases19001() {
		t.Run(tt.name, func(t *testing.T) {
			value := DPT_19001{Year: 2026, Month: 12, Day: 30, Weekday: 3, Hour: 18, Minutes: 30, Seconds: 15}
			tt.set(&value)

			assert.Equal(t, []byte{0, 126, 12, 30, 114, 30, 15, tt.byte7, tt.byte8}, value.Pack())
		})
	}
}

func TestDPT_19001_Pack_InvertsUnpack(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{"lowest values", []byte{0, 0, 1, 1, 0, 0, 0, 0, 0}},
		{"highest values", []byte{0, 255, 12, 31, 0xF7, 59, 59, 0, 0}},
		{"24:00:00", []byte{0, 126, 12, 30, 24, 0, 0, 0, 0}},
		{"leap day", []byte{0, 128, 2, 29, 0, 0, 0, 0, 0}},
		{"NoYear on 29 February", []byte{0, 126, 2, 29, 0, 0, 0, 0x10, 0}},
		{"NoDate with month and day 0", []byte{0, 126, 0, 0, 114, 30, 15, 0x08, 0}},
		{"NoTime with the highest time bits", []byte{0, 126, 12, 30, 0x7F, 63, 63, 0x02, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var value DPT_19001

			assert.NoError(t, value.Unpack(tt.data))
			assert.Equal(t, tt.data, value.Pack())
		})
	}
}

func TestDPT_19001_Pack_Invalid(t *testing.T) {
	tests := []struct {
		name   string
		change func(d *DPT_19001)
	}{
		{"year 1899", func(d *DPT_19001) { d.Year = 1899 }},
		{"year 2156", func(d *DPT_19001) { d.Year = 2156 }},
		{"month 0", func(d *DPT_19001) { d.Month = 0 }},
		{"month 13", func(d *DPT_19001) { d.Month = 13 }},
		{"2026-02-29", func(d *DPT_19001) { d.Month, d.Day = 2, 29 }},
		{"weekday 8", func(d *DPT_19001) { d.Weekday = 8 }},
		{"hour 25", func(d *DPT_19001) { d.Hour = 25 }},
		{"minutes 60", func(d *DPT_19001) { d.Minutes = 60 }},
		{"seconds 60", func(d *DPT_19001) { d.Seconds = 60 }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := referenceValue19001()
			tt.change(&value)

			assert.False(t, value.IsValid())
			assert.Equal(t, make([]byte, 9), value.Pack())
		})
	}
}

func TestDPT_19001_Unpack_InvalidLength(t *testing.T) {
	for _, length := range []int{0, 1, 8, 10} {
		t.Run(fmt.Sprintf("%d bytes", length), func(t *testing.T) {
			data := make([]byte, length)
			copy(data, referencePayload19001)
			var value DPT_19001

			assert.Equal(t, ErrInvalidLength, value.Unpack(data))
		})
	}
}

func TestDPT_19001_Unpack_OutOfRange(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{"month 0", []byte{0, 126, 0, 30, 18, 30, 15, 0, 0}},
		{"month 13", []byte{0, 126, 13, 30, 18, 30, 15, 0, 0}},
		{"day 0", []byte{0, 126, 12, 0, 18, 30, 15, 0, 0}},
		{"2026-02-29", []byte{0, 126, 2, 29, 18, 30, 15, 0, 0}},
		{"2026-04-31", []byte{0, 126, 4, 31, 18, 30, 15, 0, 0}},
		{"2100-02-29", []byte{0, 200, 2, 29, 18, 30, 15, 0, 0}},
		{"hour 25", []byte{0, 126, 12, 30, 25, 0, 0, 0, 0}},
		{"minutes 60", []byte{0, 126, 12, 30, 18, 60, 15, 0, 0}},
		{"seconds 60", []byte{0, 126, 12, 30, 18, 30, 60, 0, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var value DPT_19001

			assert.Error(t, value.Unpack(tt.data))
		})
	}
}

func TestDPT_19001_Unpack_EndOfDay(t *testing.T) {
	var value DPT_19001

	assert.NoError(t, value.Unpack([]byte{0, 126, 12, 30, 24, 0, 0, 0, 0}))
	assert.Equal(t, DPT_19001{Year: 2026, Month: 12, Day: 30, Hour: 24}, value)

	assert.Error(t, value.Unpack([]byte{0, 126, 12, 30, 24, 0, 1, 0, 0}), "24:00:01")
	assert.Error(t, value.Unpack([]byte{0, 126, 12, 30, 24, 1, 0, 0, 0}), "24:01:00")
}

func TestDPT_19001_Unpack_AbsentParts(t *testing.T) {
	tests := []struct {
		name      string
		data      []byte
		wantError bool
	}{
		{"NoDate with month and day 0", []byte{0, 126, 0, 0, 18, 30, 15, 0x08, 0}, false},
		{"NoDate keeps the time check", []byte{0, 126, 0, 0, 25, 0, 0, 0x08, 0}, true},
		{"NoTime with the highest time bits", []byte{0, 126, 12, 30, 31, 63, 63, 0x02, 0}, false},
		{"NoTime keeps the date check", []byte{0, 126, 13, 30, 18, 30, 15, 0x02, 0}, true},
		{"NoYear on 29 February", []byte{0, 126, 2, 29, 18, 30, 15, 0x10, 0}, false},
		{"NoYear on 30 February", []byte{0, 126, 2, 30, 18, 30, 15, 0x10, 0}, true},
		{"NoYear with month 13", []byte{0, 126, 13, 30, 18, 30, 15, 0x10, 0}, true},
		{"NoYear keeps the time check", []byte{0, 126, 2, 29, 25, 0, 0, 0x10, 0}, true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var value DPT_19001

			err := value.Unpack(tt.data)

			assert.Equal(t, tt.wantError, err != nil, "error: %v", err)
			if !tt.wantError {
				// Without this, an Unpack that does nothing would pass.
				assert.Equal(t, uint16(2026), value.Year)
			}
		})
	}
}

func TestDPT_19001_String(t *testing.T) {
	tests := []struct {
		name   string
		change func(d *DPT_19001)
		want   string
	}{
		{"Monday", func(d *DPT_19001) { d.Weekday = 1 }, "2026-12-30 Monday 18:30:15"},
		{"Tuesday", func(d *DPT_19001) { d.Weekday = 2 }, "2026-12-30 Tuesday 18:30:15"},
		{"Wednesday", func(d *DPT_19001) { d.Weekday = 3 }, "2026-12-30 Wednesday 18:30:15"},
		{"Thursday", func(d *DPT_19001) { d.Weekday = 4 }, "2026-12-30 Thursday 18:30:15"},
		{"Friday", func(d *DPT_19001) { d.Weekday = 5 }, "2026-12-30 Friday 18:30:15"},
		{"Saturday", func(d *DPT_19001) { d.Weekday = 6 }, "2026-12-30 Saturday 18:30:15"},
		{"Sunday", func(d *DPT_19001) { d.Weekday = 7 }, "2026-12-30 Sunday 18:30:15"},
		{"any day", func(d *DPT_19001) { d.Weekday = 0 }, "2026-12-30 18:30:15"},
		{"NoWeekday", func(d *DPT_19001) { d.NoWeekday = true }, "2026-12-30 18:30:15"},
		{
			"single digits",
			func(d *DPT_19001) {
				d.Month, d.Day, d.Weekday, d.Hour, d.Minutes, d.Seconds = 7, 1, 3, 8, 5, 9
			},
			"2026-07-01 Wednesday 08:05:09",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			value := referenceValue19001()
			tt.change(&value)

			assert.Equal(t, tt.want, value.String())
		})
	}
}

func TestDPT_19001_Unit(t *testing.T) {
	assert.Equal(t, "", DPT_19001{}.Unit())
}
