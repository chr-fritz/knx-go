package dpt

import (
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

func TestDPT_5001_Pack(t *testing.T) {
	tests := []struct {
		value float32
		raw   uint8
	}{
		{0, 0},
		{0.1, 0},
		{0.2, 1},
		{50.1, 128},
		{99.9, 255},
		{100, 255},
		{101, 255},
		{float32(math.Inf(-1)), 0},
		{float32(math.Inf(1)), 255},
		// Go leaves the integer conversion of NaN to the platform, but the bus needs a fixed value.
		{float32(math.NaN()), 0},
	}

	for _, tt := range tests {
		assert.Equal(t, packU8(tt.raw), DPT_5001(tt.value).Pack(), "value %v", tt.value)
	}
}

func TestDPT_5001_RoundTrip(t *testing.T) {
	for raw := range 256 {
		var d DPT_5001

		assert.NoError(t, d.Unpack(packU8(uint8(raw))))
		assert.Equal(t, packU8(uint8(raw)), d.Pack(), "raw value %d", raw)
	}
}

func TestDPT_5003_Pack(t *testing.T) {
	tests := []struct {
		value float32
		raw   uint8
	}{
		{0, 0},
		{0.5, 0},
		{1, 1},
		{180.1, 128},
		{359.9, 255},
		{360, 255},
		{361, 255},
		{float32(math.Inf(-1)), 0},
		{float32(math.Inf(1)), 255},
		// Go leaves the integer conversion of NaN to the platform, but the bus needs a fixed value.
		{float32(math.NaN()), 0},
	}

	for _, tt := range tests {
		assert.Equal(t, packU8(tt.raw), DPT_5003(tt.value).Pack(), "value %v", tt.value)
	}
}

func TestDPT_5003_RoundTrip(t *testing.T) {
	for raw := range 256 {
		var d DPT_5003

		assert.NoError(t, d.Unpack(packU8(uint8(raw))))
		assert.Equal(t, packU8(uint8(raw)), d.Pack(), "raw value %d", raw)
	}
}
