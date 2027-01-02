// Copyright 2017 Ole Krüger.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"bytes"
	"math"
	"math/rand"
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Test DPT 5.001 (Scaling) with values within range
func TestDPT_5001(t *testing.T) {
	var buf []byte
	var src, dst DPT_5001

	// Calculate the quantization error we expect
	const Q = float32(100) / 255

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value *= 100

		// Pack and unpack to test value
		src = DPT_5001(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_5001! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if math.IsNaN(float64(dst)) {
			t.Errorf("Value \"%s\" is not a valid number! Original value was \"%v\".", dst, value)
		}
		if abs(float32(dst)-value) > (Q + epsilon) {
			t.Errorf("Value \"%s\" after pack/unpack above quantization noise! Original value was \"%v\", noise is \"%f\"", dst, value, Q)
		}
	}
}

// Test DPT 5.003 (Angle) with values within range
func TestDPT_5003(t *testing.T) {
	var buf []byte
	var src, dst DPT_5003

	// Calculate the quantization error we expect
	const Q = float32(360) / 255

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value *= 360

		// Pack and unpack to test value
		src = DPT_5003(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_5003! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if math.IsNaN(float64(dst)) {
			t.Errorf("Value \"%s\" is not a valid number! Original value was \"%v\".", dst, value)
		}
		if abs(float32(dst)-value) > (Q + epsilon) {
			t.Errorf("Value \"%s\" after pack/unpack above quantization noise! Original value was \"%v\", noise is \"%f\"", dst, value, Q)
		}
	}
}

func checkPackU8(t *testing.T, name string, tests []packedValue) {
	t.Helper()

	for _, tt := range tests {
		want := []byte{0, byte(tt.raw)}
		if got := datapointOf(t, name, tt.value).Pack(); !bytes.Equal(got, want) {
			t.Errorf("Pack() of DPT %s with %v = %v, want %v", name, tt.value, got, want)
		}
	}
}

func checkEveryRawU8(t *testing.T, name string, maximum float32) {
	t.Helper()

	for raw := range 256 {
		data := []byte{0, byte(raw)}

		d := produceDatapoint(t, name)
		if err := d.Unpack(data); err != nil {
			t.Fatalf("Unpack(%v) = %v", data, err)
		}

		got := datapointNumber(d, reflect.TypeFor[float32]()).(float32)
		want := float32(raw) * maximum / 255
		if abs(got-want) > epsilon {
			t.Fatalf("Unpack(%v) gives %v, want %v", data, got, want)
		}
		if got := d.Pack(); !bytes.Equal(got, data) {
			t.Fatalf("Pack() after Unpack(%v) = %v, value %s", data, got, d)
		}
	}
}

func TestDPT_5001_EveryRawValue(t *testing.T) {
	checkEveryRawU8(t, "5.001", 100)
}

func TestDPT_5001_Pack(t *testing.T) {
	checkPackU8(t, "5.001", []packedValue{
		{0.19, 0},
		{0.2, 1},
		{49.9, 127},
		{50.1, 128},
		{99.7, 254},
		{99.9, 255},
	})
}

func TestDPT_5001_Pack_LimitsToRange(t *testing.T) {
	checkPackU8(t, "5.001", []packedValue{
		{float32(math.Inf(-1)), 0},
		{-1, 0},
		{0, 0},
		{100, 255},
		{101, 255},
		{float32(math.Inf(1)), 255},
	})
}

func TestDPT_5001_Pack_NaN(t *testing.T) {
	checkPackU8(t, "5.001", []packedValue{{float32(math.NaN()), 0}})
}

func TestDPT_5003_EveryRawValue(t *testing.T) {
	checkEveryRawU8(t, "5.003", 360)
}

func TestDPT_5003_Pack(t *testing.T) {
	checkPackU8(t, "5.003", []packedValue{
		{0.7, 0},
		{0.71, 1},
		{1, 1},
		{179.9, 127},
		{180.1, 128},
		{359.2, 254},
		{359.5, 255},
	})
}

func TestDPT_5003_Pack_LimitsToRange(t *testing.T) {
	checkPackU8(t, "5.003", []packedValue{
		{float32(math.Inf(-1)), 0},
		{-1, 0},
		{0, 0},
		{360, 255},
		{361, 255},
		{float32(math.Inf(1)), 255},
	})
}

func TestDPT_5003_Pack_NaN(t *testing.T) {
	checkPackU8(t, "5.003", []packedValue{{float32(math.NaN()), 0}})
}

func TestDPT_5005(t *testing.T) {
	knxValue := []byte{0, 42}
	dptValue := DPT_5005(42)

	var tmpDPT DPT_5005
	assert.NoError(t, tmpDPT.Unpack(knxValue))
	assert.Equal(t, dptValue, tmpDPT)

	assert.Equal(t, knxValue, dptValue.Pack())

	assert.Equal(t, "42", dptValue.String())
}

func TestDPT_5_CounterTypes(t *testing.T) {
	tests := []datapointSpec{
		{
			name: "5.006",
			kind: reflect.Uint8,
			unit: "",
			examples: []datapointExample{
				{uint8(0), []byte{0, 0x00}, "0"},
				{uint8(127), []byte{0, 0x7F}, "127"},
				{uint8(254), []byte{0, 0xFE}, "254"},
			},
		},
		{
			name: "5.010",
			kind: reflect.Uint8,
			unit: "counter pulses",
			examples: []datapointExample{
				{uint8(0), []byte{0, 0x00}, "0 counter pulses"},
				{uint8(128), []byte{0, 0x80}, "128 counter pulses"},
				{uint8(255), []byte{0, 0xFF}, "255 counter pulses"},
			},
		},
		{
			name: "5.100",
			kind: reflect.Uint8,
			unit: "fan stage",
			examples: []datapointExample{
				{uint8(0), []byte{0, 0x00}, "0 fan stage"},
				{uint8(128), []byte{0, 0x80}, "128 fan stage"},
				{uint8(255), []byte{0, 0xFF}, "255 fan stage"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func TestDPT_5006_Unpack_Reserved(t *testing.T) {
	d := datapointOf(t, "5.006", uint8(127))

	assert.Error(t, d.Unpack([]byte{0, 0xFF}))
	assert.Equal(t, uint8(127), datapointNumber(d, reflect.TypeFor[uint8]()))
}

func TestDPT_5006_Pack_LimitsToRange(t *testing.T) {
	d := datapointOf(t, "5.006", uint8(255))

	assert.Equal(t, []byte{0, 0xFE}, d.Pack())
}
