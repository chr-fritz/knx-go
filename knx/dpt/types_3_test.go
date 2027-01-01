// Copyright 2026 Christian Fritz.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDPT_3_SignedStepTypes(t *testing.T) {
	tests := []datapointSpec{
		{
			name: "3.007",
			kind: reflect.Int8,
			unit: "",
			examples: []datapointExample{
				{int8(-7), []byte{0x07}, "Decrease 7"},
				{int8(-6), []byte{0x06}, "Decrease 6"},
				{int8(-5), []byte{0x05}, "Decrease 5"},
				{int8(-4), []byte{0x04}, "Decrease 4"},
				{int8(-3), []byte{0x03}, "Decrease 3"},
				{int8(-2), []byte{0x02}, "Decrease 2"},
				{int8(-1), []byte{0x01}, "Decrease 1"},
				{int8(0), []byte{0x00}, "Break"},
				{int8(1), []byte{0x09}, "Increase 1"},
				{int8(2), []byte{0x0A}, "Increase 2"},
				{int8(3), []byte{0x0B}, "Increase 3"},
				{int8(4), []byte{0x0C}, "Increase 4"},
				{int8(5), []byte{0x0D}, "Increase 5"},
				{int8(6), []byte{0x0E}, "Increase 6"},
				{int8(7), []byte{0x0F}, "Increase 7"},
			},
		},
		{
			name: "3.008",
			kind: reflect.Int8,
			unit: "",
			examples: []datapointExample{
				{int8(-7), []byte{0x07}, "Up 7"},
				{int8(-6), []byte{0x06}, "Up 6"},
				{int8(-5), []byte{0x05}, "Up 5"},
				{int8(-4), []byte{0x04}, "Up 4"},
				{int8(-3), []byte{0x03}, "Up 3"},
				{int8(-2), []byte{0x02}, "Up 2"},
				{int8(-1), []byte{0x01}, "Up 1"},
				{int8(0), []byte{0x00}, "Break"},
				{int8(1), []byte{0x09}, "Down 1"},
				{int8(2), []byte{0x0A}, "Down 2"},
				{int8(3), []byte{0x0B}, "Down 3"},
				{int8(4), []byte{0x0C}, "Down 4"},
				{int8(5), []byte{0x0D}, "Down 5"},
				{int8(6), []byte{0x0E}, "Down 6"},
				{int8(7), []byte{0x0F}, "Down 7"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func TestDPT_3_SignedStepTypes_Unpack_BreakWithDirection(t *testing.T) {
	for _, name := range []string{"3.007", "3.008"} {
		t.Run(name, func(t *testing.T) {
			// A value other than 0, so that an Unpack that does nothing fails.
			d := datapointOf(t, name, int8(5))

			assert.NoError(t, d.Unpack([]byte{0x08}))
			assert.Equal(t, int8(0), datapointNumber(d, reflect.TypeFor[int8]()))
			assert.Equal(t, "Break", d.String())
		})
	}
}

func TestDPT_3_SignedStepTypes_Unpack_ReservedBits(t *testing.T) {
	for _, name := range []string{"3.007", "3.008"} {
		t.Run(name, func(t *testing.T) {
			for raw := 0x10; raw <= 0xFF; raw++ {
				d := datapointOf(t, name, int8(5))

				assert.ErrorIs(t, d.Unpack([]byte{byte(raw)}), ErrBadReservedBits, "payload %02X", raw)
				assert.Equal(t, int8(5), datapointNumber(d, reflect.TypeFor[int8]()), "payload %02X", raw)
			}
		})
	}
}

func TestDPT_3_SignedStepTypes_Pack_LimitsToRange(t *testing.T) {
	tests := []struct {
		value int8
		want  []byte
	}{
		{-128, []byte{0x07}},
		{-8, []byte{0x07}},
		{8, []byte{0x0F}},
		{127, []byte{0x0F}},
	}
	for _, name := range []string{"3.007", "3.008"} {
		for _, tt := range tests {
			t.Run(fmt.Sprintf("%s %d", name, tt.value), func(t *testing.T) {
				assert.Equal(t, tt.want, datapointOf(t, name, tt.value).Pack())
			})
		}
	}
}

func TestDPT_3_SignedStepTypes_String_Minimum(t *testing.T) {
	tests := []struct {
		name string
		want string
	}{
		{"3.007", "Decrease 128"},
		{"3.008", "Up 128"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, datapointOf(t, tt.name, int8(-128)).String())
		})
	}
}
