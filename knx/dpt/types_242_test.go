// Copyright 2022 Korbinian Pauli.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDPT_242600(t *testing.T) {
	var buf []byte
	var dst DPT_242600
	sources := []DPT_242600{
		{X: 0, Y: 0, YBrightness: 1, ColorValid: true, BrightnessValid: true},
		{X: 65535, Y: 1, YBrightness: 255, ColorValid: true, BrightnessValid: true},
		{X: 32767, Y: 32767, YBrightness: 127, ColorValid: true, BrightnessValid: true},
		{X: 6553, Y: 58981, YBrightness: 127, ColorValid: true, BrightnessValid: true},
	}

	for _, src := range sources {
		buf = src.Pack()
		err := dst.Unpack(buf)

		if err != nil {
			t.Error(err)
		}

		if !reflect.DeepEqual(src, dst) {
			fmt.Printf("%+v\n", src)
			fmt.Printf("%+v\n", dst)
			t.Errorf("Value \"%s\" after pack/unpack for DPT_242600 differs. Original value was \"%v\"!", dst, src)
		}
	}
}

// Fixed bytes, because a round trip also passes when Pack and Unpack swap the same bits.
var validBitsOf242600 = []struct {
	name  string
	value DPT_242600
	data  []byte
}{
	{
		name:  "none valid",
		value: DPT_242600{X: 0x1234, Y: 0x5678, YBrightness: 0x9A},
		data:  []byte{0, 0x12, 0x34, 0x56, 0x78, 0x9A, 0x00},
	},
	{
		name:  "only brightness valid",
		value: DPT_242600{X: 0x1234, Y: 0x5678, YBrightness: 0x9A, BrightnessValid: true},
		data:  []byte{0, 0x12, 0x34, 0x56, 0x78, 0x9A, 0x01},
	},
	{
		name:  "only colour valid",
		value: DPT_242600{X: 0x1234, Y: 0x5678, YBrightness: 0x9A, ColorValid: true},
		data:  []byte{0, 0x12, 0x34, 0x56, 0x78, 0x9A, 0x02},
	},
	{
		name:  "both valid",
		value: DPT_242600{X: 0x1234, Y: 0x5678, YBrightness: 0x9A, ColorValid: true, BrightnessValid: true},
		data:  []byte{0, 0x12, 0x34, 0x56, 0x78, 0x9A, 0x03},
	},
}

func TestDPT_242600_Unpack_ValidBits(t *testing.T) {
	for _, tt := range validBitsOf242600 {
		t.Run(tt.name, func(t *testing.T) {
			var got DPT_242600
			assert.NoError(t, got.Unpack(tt.data))
			assert.Equal(t, tt.value, got)
		})
	}
}

func TestDPT_242600_Pack_ValidBits(t *testing.T) {
	for _, tt := range validBitsOf242600 {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.data, tt.value.Pack())
		})
	}
}

func TestDPT_242600_Unpack_InvalidLength(t *testing.T) {
	preset := DPT_242600{X: 0x1234, Y: 0x5678, YBrightness: 0x9A, ColorValid: true}
	for _, length := range []int{0, 1, 6, 8} {
		t.Run(fmt.Sprintf("%d bytes", length), func(t *testing.T) {
			got := preset
			assert.ErrorIs(t, got.Unpack(make([]byte, length)), ErrInvalidLength)
			assert.Equal(t, preset, got)
		})
	}
}

func TestDPT_242600_Unpack_KeepsCauseOfError(t *testing.T) {
	var got DPT_242600
	err := got.Unpack([]byte{0, 0x12, 0x34, 0x56, 0x78, 0x9A, 0xFF})
	assert.ErrorIs(t, err, ErrBadReservedBits)
}
