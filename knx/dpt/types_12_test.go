// Copyright 2017 Ole Krüger.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"math/rand"
	"reflect"
	"testing"
)

// Test DPT 12.001 (Unsigned counter) with values within range
func TestDPT_12001(t *testing.T) {
	var buf []byte
	var src, dst DPT_12001

	for i := 1; i <= 10; i++ {
		value := rand.Uint32()

		// Pack and unpack to test value
		src = DPT_12001(value)
		if uint32(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_12001! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if uint32(dst) != value {
			t.Errorf("Value \"%s\" after pack/unpack different from Original value. Was \"%v\"", dst, value)
		}
	}
}

func TestDPT_12_TimeAndVolumeTypes(t *testing.T) {
	tests := []datapointSpec{
		{
			name: "12.100",
			kind: reflect.Uint32,
			unit: "s",
			examples: []datapointExample{
				{uint32(0), []byte{0, 0x00, 0x00, 0x00, 0x00}, "0 s"},
				{uint32(305419896), []byte{0, 0x12, 0x34, 0x56, 0x78}, "305419896 s"},
				{uint32(4294967295), []byte{0, 0xFF, 0xFF, 0xFF, 0xFF}, "4294967295 s"},
			},
		},
		{
			name: "12.101",
			kind: reflect.Uint32,
			unit: "min",
			examples: []datapointExample{
				{uint32(0), []byte{0, 0x00, 0x00, 0x00, 0x00}, "0 min"},
				{uint32(305419896), []byte{0, 0x12, 0x34, 0x56, 0x78}, "305419896 min"},
				{uint32(4294967295), []byte{0, 0xFF, 0xFF, 0xFF, 0xFF}, "4294967295 min"},
			},
		},
		{
			name: "12.102",
			kind: reflect.Uint32,
			unit: "h",
			examples: []datapointExample{
				{uint32(0), []byte{0, 0x00, 0x00, 0x00, 0x00}, "0 h"},
				{uint32(305419896), []byte{0, 0x12, 0x34, 0x56, 0x78}, "305419896 h"},
				{uint32(4294967295), []byte{0, 0xFF, 0xFF, 0xFF, 0xFF}, "4294967295 h"},
			},
		},
		{
			name: "12.1200",
			kind: reflect.Uint32,
			unit: "l",
			examples: []datapointExample{
				{uint32(0), []byte{0, 0x00, 0x00, 0x00, 0x00}, "0 l"},
				{uint32(305419896), []byte{0, 0x12, 0x34, 0x56, 0x78}, "305419896 l"},
				{uint32(4294967295), []byte{0, 0xFF, 0xFF, 0xFF, 0xFF}, "4294967295 l"},
			},
		},
		{
			name: "12.1201",
			kind: reflect.Uint32,
			unit: "m³",
			examples: []datapointExample{
				{uint32(0), []byte{0, 0x00, 0x00, 0x00, 0x00}, "0 m³"},
				{uint32(305419896), []byte{0, 0x12, 0x34, 0x56, 0x78}, "305419896 m³"},
				{uint32(4294967295), []byte{0, 0xFF, 0xFF, 0xFF, 0xFF}, "4294967295 m³"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}
