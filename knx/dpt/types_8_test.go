// Copyright 2017 Ole Krüger.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"testing"

	"bytes"
	"math"
	"math/rand"
	"reflect"
	"strings"
)

// packedValue is a value and the raw value Pack sends for it. No value lies
// halfway between two steps, because the rounding of a half is not specified.
type packedValue struct {
	value float32
	raw   int16
}

var nearestHundredths = []packedValue{
	{-327.676, -32768},
	{-1.006, -101},
	{-1.004, -100},
	{-0.006, -1},
	{0.004, 0},
	{0.006, 1},
	{1.004, 100},
	{1.006, 101},
	{327.656, 32766},
}

func hundredthsOutOfRange(highest int16) []packedValue {
	return []packedValue{
		{float32(math.Inf(-1)), -32768},
		{-1e10, -32768},
		{-400, -32768},
		{-327.69, -32768},
		{327.68, highest},
		{400, highest},
		{1e10, highest},
		{float32(math.Inf(1)), highest},
		{float32(math.NaN()), 0},
	}
}

func checkPack(t *testing.T, name string, tests []packedValue) {
	t.Helper()

	for _, tt := range tests {
		want := []byte{0, byte(tt.raw >> 8), byte(tt.raw)}
		if got := datapointOf(t, name, tt.value).Pack(); !bytes.Equal(got, want) {
			t.Errorf("Pack() of DPT %s with %v = %v, want %v", name, tt.value, got, want)
		}
	}
}

func checkEveryRawV16(t *testing.T, name string, stepsPerUnit float32) {
	t.Helper()

	for raw := math.MinInt16; raw <= math.MaxInt16; raw++ {
		data := []byte{0, byte(raw >> 8), byte(raw)}

		d := produceDatapoint(t, name)
		if err := d.Unpack(data); err != nil {
			t.Fatalf("Unpack(%v) = %v", data, err)
		}

		got := datapointNumber(d, reflect.TypeFor[float32]()).(float32)
		want := float32(raw) / stepsPerUnit
		if abs(got-want) > epsilon {
			t.Fatalf("Unpack(%v) gives %v, want %v", data, got, want)
		}
		if got := d.Pack(); !bytes.Equal(got, data) {
			t.Fatalf("Pack() after Unpack(%v) = %v, value %s", data, got, d)
		}
	}
}

// Test DPT 8.001 with values within range
func TestDPT_8001(t *testing.T) {
	var buf []byte
	var src, dst DPT_8001

	for i := 1; i <= 10; i++ {
		value := int16(rand.Uint32() % math.MaxInt16)

		// Pack and unpack to test value
		src = DPT_8001(value)
		if int16(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_8001! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if int16(dst) != value {
			t.Errorf("Value \"%s\" after pack/unpack different from Original value. Was \"%v\"", dst, value)
		}
	}
}

// Test DPT 8.002 with values within range
func TestDPT_8002(t *testing.T) {
	var buf []byte
	var src, dst DPT_8002

	for i := 1; i <= 10; i++ {
		value := int16(rand.Uint32() % math.MaxInt16)

		// Pack and unpack to test value
		src = DPT_8002(value)
		if int16(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_8002! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if int16(dst) != value {
			t.Errorf("Value \"%s\" after pack/unpack different from Original value. Was \"%v\"", dst, value)
		}
	}
}

// Test that every raw value of DPT 8.003 is unpacked and packed back unchanged
func TestDPT_8003(t *testing.T) {
	checkEveryRawV16(t, "8.003", 100)
}

func TestDPT_8003_Unpack(t *testing.T) {
	datapointSpec{
		name:     "8.003",
		examples: []datapointExample{{value: float32(1), data: []byte{0, 0, 100}}},
	}.checkInvalidLengths(t)
}

func TestDPT_8003_Pack(t *testing.T) {
	checkPack(t, "8.003", nearestHundredths)
}

func TestDPT_8003_Pack_LimitsToRange(t *testing.T) {
	checkPack(t, "8.003", hundredthsOutOfRange(32767))
}

// Test that every raw value of DPT 8.004 is unpacked and packed back unchanged
func TestDPT_8004(t *testing.T) {
	checkEveryRawV16(t, "8.004", 10)
}

func TestDPT_8004_Unpack(t *testing.T) {
	datapointSpec{
		name:     "8.004",
		examples: []datapointExample{{value: float32(1), data: []byte{0, 0, 10}}},
	}.checkInvalidLengths(t)
}

func TestDPT_8004_Pack(t *testing.T) {
	checkPack(t, "8.004", []packedValue{
		{-3276.76, -32768},
		{-1.06, -11},
		{-1.04, -10},
		{-0.06, -1},
		{0.04, 0},
		{0.06, 1},
		{1.04, 10},
		{1.06, 11},
		{3276.56, 32766},
	})
}

func TestDPT_8004_Pack_LimitsToRange(t *testing.T) {
	checkPack(t, "8.004", []packedValue{
		{float32(math.Inf(-1)), -32768},
		{-1e10, -32768},
		{-4000, -32768},
		{-3276.9, -32768},
		{3276.8, 32767},
		{4000, 32767},
		{1e10, 32767},
		{float32(math.Inf(1)), 32767},
		{float32(math.NaN()), 0},
	})
}

// Test DPT 8.005 with values within range
func TestDPT_8005(t *testing.T) {
	var buf []byte
	var src, dst DPT_8005

	for i := 1; i <= 10; i++ {
		value := int16(rand.Uint32() % math.MaxInt16)

		// Pack and unpack to test value
		src = DPT_8005(value)
		if int16(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_8005! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if int16(dst) != value {
			t.Errorf("Value \"%s\" after pack/unpack different from Original value. Was \"%v\"", dst, value)
		}
	}
}

// Test DPT 8.006 with values within range
func TestDPT_8006(t *testing.T) {
	var buf []byte
	var src, dst DPT_8006

	for i := 1; i <= 10; i++ {
		value := int16(rand.Uint32() % math.MaxInt16)

		// Pack and unpack to test value
		src = DPT_8006(value)
		if int16(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_8006! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if int16(dst) != value {
			t.Errorf("Value \"%s\" after pack/unpack different from Original value. Was \"%v\"", dst, value)
		}
	}
}

// Test DPT 8.007 with values within range
func TestDPT_8007(t *testing.T) {
	var buf []byte
	var src, dst DPT_8007

	for i := 1; i <= 10; i++ {
		value := int16(rand.Uint32() % math.MaxInt16)

		// Pack and unpack to test value
		src = DPT_8007(value)
		if int16(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_8007! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if int16(dst) != value {
			t.Errorf("Value \"%s\" after pack/unpack different from Original value. Was \"%v\"", dst, value)
		}
	}
}

// Test that every raw value of DPT 8.010 is unpacked and packed back unchanged
func TestDPT_8010(t *testing.T) {
	checkEveryRawV16(t, "8.010", 100)
}

func TestDPT_8010_Unpack(t *testing.T) {
	datapointSpec{
		name:     "8.010",
		examples: []datapointExample{{value: float32(1), data: []byte{0, 0, 100}}},
	}.checkInvalidLengths(t)
}

func TestDPT_8010_Pack(t *testing.T) {
	checkPack(t, "8.010", nearestHundredths)
}

func TestDPT_8010_Pack_LimitsToRange(t *testing.T) {
	checkPack(t, "8.010", hundredthsOutOfRange(32766))
}

// The KNX standard reserves the raw value 7FFF of DPT 8.010 for invalid data, so
// only the value Unpack returns for it may be sent as 7FFF.
func TestDPT_8010_Pack_InvalidData(t *testing.T) {
	checkPack(t, "8.010", []packedValue{
		{327.666, 32766},
		{math.Nextafter32(327.67, 0), 32766},
		{327.67, 32767},
		{math.Nextafter32(327.67, 400), 32766},
		{327.674, 32766},
	})
}

func TestDPT_8010_Unpack_InvalidData(t *testing.T) {
	var value DPT_8010
	if err := value.Unpack([]byte{0, 0x7F, 0xFF}); err != nil {
		t.Fatalf("Unpack of raw value 7FFF = %v", err)
	}
	if got, want := float32(value), float32(327.67); got != want {
		t.Errorf("Unpack of raw value 7FFF gives %v, want %v", got, want)
	}
}

// Test DPT 8.011 (°) with values within range
func TestDPT_8011(t *testing.T) {
	var buf []byte
	var src, dst DPT_8011

	for i := 1; i <= 10; i++ {
		value := int16(rand.Uint32() % math.MaxInt16)

		// Pack and unpack to test value
		src = DPT_8011(value)
		if int16(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_8011! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if int16(dst) != value {
			t.Errorf("Value \"%s\" after pack/unpack different from Original value. Was \"%v\"", dst, value)
		}
	}
}

func TestDPT_8003_Unit(t *testing.T) {
	value := DPT_8003(1.5)

	if got, want := value.Unit(), "s"; got != want {
		t.Errorf("Unit() = %q, want %q", got, want)
	}
	// Only the unit is specified, not the number of decimals.
	if got, want := value.String(), " s"; !strings.HasSuffix(got, want) {
		t.Errorf("String() = %q, want suffix %q", got, want)
	}
}

func TestDPT_8004_Unit(t *testing.T) {
	value := DPT_8004(1.5)

	if got, want := value.Unit(), "s"; got != want {
		t.Errorf("Unit() = %q, want %q", got, want)
	}
	// Only the unit is specified, not the number of decimals.
	if got, want := value.String(), " s"; !strings.HasSuffix(got, want) {
		t.Errorf("String() = %q, want suffix %q", got, want)
	}
}

func TestDPT_8012(t *testing.T) {
	datapointSpec{
		name: "8.012",
		kind: reflect.Int16,
		unit: "m",
		examples: []datapointExample{
			{int16(-32768), []byte{0, 0x80, 0x00}, "-32768 m"},
			{int16(-4661), []byte{0, 0xED, 0xCB}, "-4661 m"},
			{int16(0), []byte{0, 0x00, 0x00}, "0 m"},
			{int16(4660), []byte{0, 0x12, 0x34}, "4660 m"},
			{int16(32767), []byte{0, 0x7F, 0xFF}, "32767 m"},
		},
	}.check(t)
}
