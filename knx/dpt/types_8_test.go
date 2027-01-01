// Copyright 2017 Ole Krüger.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"testing"

	"math"
	"math/rand"
	"reflect"
	"strings"
)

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

// Test DPT 8.003 with values within range
func TestDPT_8003(t *testing.T) {
	var buf []byte
	var src, dst DPT_8003

	for i := 1; i <= 10; i++ {
		value := float32(int16(rand.Int31())) / 100

		// Pack and unpack to test value
		src = DPT_8003(value)

		if float32(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_8003! Has value \"%s\".", value, src)
		}

		buf = src.Pack()
		dst.Unpack(buf)

		if abs(float32(dst)-value) > 0.01 {
			t.Errorf("Value \"%s\" after pack/unpack different from original value. Was \"%s\"", dst, src)
		}
	}
}

// Test DPT 8.004 with values within range
func TestDPT_8004(t *testing.T) {
	var buf []byte
	var src, dst DPT_8004

	for i := 1; i <= 10; i++ {
		value := float32(int16(rand.Int31())) / 10

		// Pack and unpack to test value
		src = DPT_8004(value)
		if float32(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_8004! Has value \"%s\".", value, src)
		}

		buf = src.Pack()
		dst.Unpack(buf)

		if abs(float32(dst)-value) > 0.1 {
			t.Errorf("Value \"%s\" after pack/unpack different from original value. Was \"%s\"", dst, src)
		}
	}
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

// Test DPT 8.010 with values within range
func TestDPT_8010(t *testing.T) {
	var buf []byte
	var src, dst DPT_8010

	for i := 1; i <= 10; i++ {
		value := float32(int16(rand.Int31())) / 100

		// Pack and unpack to test value
		src = DPT_8010(value)
		if float32(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_8010! Has value \"%s\".", value, src)
		}

		buf = src.Pack()
		dst.Unpack(buf)

		if abs(float32(dst)-value) > 0.01 {
			t.Errorf("Value \"%s\" after pack/unpack different from original value. Was \"%s\"", dst, src)
		}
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
