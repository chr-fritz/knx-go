// Copyright 2017 Ole Krüger.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"testing"

	"bytes"
	"errors"
	"math"
	"math/rand"
)

// Test DPT 7.001 (pulses) with values within range
func TestDPT_7001(t *testing.T) {
	var buf []byte
	var src, dst DPT_7001

	for i := 1; i <= 10; i++ {
		value := uint16(rand.Uint32() % math.MaxUint16)

		// Pack and unpack to test value
		src = DPT_7001(value)
		if uint16(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_7001! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if uint16(dst) != value {
			t.Errorf("Value \"%s\" after pack/unpack different from Original value. Was \"%v\"", dst, value)
		}
	}
}

// Test DPT 7.002 (ms) with values within range
func TestDPT_7002(t *testing.T) {
	var buf []byte
	var src, dst DPT_7002

	for i := 1; i <= 10; i++ {
		value := uint16(rand.Uint32() % math.MaxUint16)

		// Pack and unpack to test value
		src = DPT_7002(value)
		if uint16(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_7002! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if uint16(dst) != value {
			t.Errorf("Value \"%s\" after pack/unpack different from Original value. Was \"%v\"", dst, value)
		}
	}
}

// Test that every raw value of DPT 7.003 is unpacked in seconds and packed back unchanged
func TestDPT_7003(t *testing.T) {
	for raw := range math.MaxUint16 + 1 {
		data := []byte{0, byte(raw >> 8), byte(raw)}

		var value DPT_7003
		if err := value.Unpack(data); err != nil {
			t.Fatalf("Unpack(%v) = %v", data, err)
		}
		if got, want := float32(value), float32(raw)/100; abs(got-want) > epsilon {
			t.Fatalf("Unpack(%v) gives %v seconds, want %v", data, got, want)
		}
		if got := value.Pack(); !bytes.Equal(got, data) {
			t.Fatalf("Pack() after Unpack(%v) = %v", data, got)
		}
	}
}

func TestDPT_7003_Unpack(t *testing.T) {
	var value DPT_7003
	if err := value.Unpack([]byte{0, 0, 100}); err != nil {
		t.Fatalf("Unpack of raw value 100 = %v", err)
	}
	if got, want := float32(value), float32(1); got != want {
		t.Errorf("Unpack of raw value 100 gives %v seconds, want %v", got, want)
	}

	for _, data := range [][]byte{nil, {0}, {0, 100}, {0, 0, 0, 100}} {
		if err := value.Unpack(data); !errors.Is(err, ErrInvalidLength) {
			t.Errorf("Unpack(%v) = %v, want ErrInvalidLength", data, err)
		}
	}
}

func TestDPT_7003_Pack(t *testing.T) {
	tests := []struct {
		seconds float32
		raw     uint16
	}{
		{-1, 0},
		{-0.01, 0},
		{0, 0},
		{1, 100},
		{1.004, 100},
		{1.006, 101},
		{655.35, 65535},
		{655.36, 65535},
		{1000, 65535},
		{float32(math.Inf(-1)), 0},
		{float32(math.Inf(1)), 65535},
		// Go leaves the integer conversion of NaN to the platform, but the bus needs a fixed value.
		{float32(math.NaN()), 0},
	}

	for _, tt := range tests {
		want := []byte{0, byte(tt.raw >> 8), byte(tt.raw)}
		if got := DPT_7003(tt.seconds).Pack(); !bytes.Equal(got, want) {
			t.Errorf("Pack() of %v seconds = %v, want %v", tt.seconds, got, want)
		}
	}
}

func TestDPT_7003_String(t *testing.T) {
	tests := []struct {
		seconds float32
		want    string
	}{
		{0, "0.00 s"},
		{1, "1.00 s"},
		{1.25, "1.25 s"},
		{655.35, "655.35 s"},
	}

	for _, tt := range tests {
		value := DPT_7003(tt.seconds)
		if got := value.String(); got != tt.want {
			t.Errorf("String() of %v seconds = %q, want %q", tt.seconds, got, tt.want)
		}
		if got, want := value.Unit(), "s"; got != want {
			t.Errorf("Unit() = %q, want %q", got, want)
		}
	}
}

// Test that every raw value of DPT 7.004 is unpacked in seconds and packed back unchanged
func TestDPT_7004(t *testing.T) {
	for raw := range math.MaxUint16 + 1 {
		data := []byte{0, byte(raw >> 8), byte(raw)}

		var value DPT_7004
		if err := value.Unpack(data); err != nil {
			t.Fatalf("Unpack(%v) = %v", data, err)
		}
		if got, want := float32(value), float32(raw)/10; abs(got-want) > epsilon {
			t.Fatalf("Unpack(%v) gives %v seconds, want %v", data, got, want)
		}
		if got := value.Pack(); !bytes.Equal(got, data) {
			t.Fatalf("Pack() after Unpack(%v) = %v", data, got)
		}
	}
}

func TestDPT_7004_Unpack(t *testing.T) {
	var value DPT_7004
	if err := value.Unpack([]byte{0, 0, 100}); err != nil {
		t.Fatalf("Unpack of raw value 100 = %v", err)
	}
	if got, want := float32(value), float32(10); got != want {
		t.Errorf("Unpack of raw value 100 gives %v seconds, want %v", got, want)
	}

	for _, data := range [][]byte{nil, {0}, {0, 100}, {0, 0, 0, 100}} {
		if err := value.Unpack(data); !errors.Is(err, ErrInvalidLength) {
			t.Errorf("Unpack(%v) = %v, want ErrInvalidLength", data, err)
		}
	}
}

func TestDPT_7004_Pack(t *testing.T) {
	tests := []struct {
		seconds float32
		raw     uint16
	}{
		{-1, 0},
		{-0.1, 0},
		{0, 0},
		{10, 100},
		{1.04, 10},
		{1.06, 11},
		{6553.5, 65535},
		{6553.6, 65535},
		{10000, 65535},
		{float32(math.Inf(-1)), 0},
		{float32(math.Inf(1)), 65535},
		// Go leaves the integer conversion of NaN to the platform, but the bus needs a fixed value.
		{float32(math.NaN()), 0},
	}

	for _, tt := range tests {
		want := []byte{0, byte(tt.raw >> 8), byte(tt.raw)}
		if got := DPT_7004(tt.seconds).Pack(); !bytes.Equal(got, want) {
			t.Errorf("Pack() of %v seconds = %v, want %v", tt.seconds, got, want)
		}
	}
}

func TestDPT_7004_String(t *testing.T) {
	tests := []struct {
		seconds float32
		want    string
	}{
		{0, "0.0 s"},
		{10, "10.0 s"},
		{1.5, "1.5 s"},
		{6553.5, "6553.5 s"},
	}

	for _, tt := range tests {
		value := DPT_7004(tt.seconds)
		if got := value.String(); got != tt.want {
			t.Errorf("String() of %v seconds = %q, want %q", tt.seconds, got, tt.want)
		}
		if got, want := value.Unit(), "s"; got != want {
			t.Errorf("Unit() = %q, want %q", got, want)
		}
	}
}

// Test DPT 7.005 (s) with values within range
func TestDPT_7005(t *testing.T) {
	var buf []byte
	var src, dst DPT_7005

	for i := 1; i <= 10; i++ {
		value := uint16(rand.Uint32() % math.MaxUint16)

		// Pack and unpack to test value
		src = DPT_7005(value)
		if uint16(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_7005! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if uint16(dst) != value {
			t.Errorf("Value \"%s\" after pack/unpack different from Original value. Was \"%v\"", dst, value)
		}
	}
}

// Test DPT 7.006 (min) with values within range
func TestDPT_7006(t *testing.T) {
	var buf []byte
	var src, dst DPT_7006

	for i := 1; i <= 10; i++ {
		value := uint16(rand.Uint32() % math.MaxUint16)

		// Pack and unpack to test value
		src = DPT_7006(value)
		if uint16(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_7006! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if uint16(dst) != value {
			t.Errorf("Value \"%s\" after pack/unpack different from Original value. Was \"%v\"", dst, value)
		}
	}
}

// Test DPT 7.007 (h) with values within range
func TestDPT_7007(t *testing.T) {
	var buf []byte
	var src, dst DPT_7007

	for i := 1; i <= 10; i++ {
		value := uint16(rand.Uint32() % math.MaxUint16)

		// Pack and unpack to test value
		src = DPT_7007(value)
		if uint16(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_7007! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if uint16(dst) != value {
			t.Errorf("Value \"%s\" after pack/unpack different from Original value. Was \"%v\"", dst, value)
		}
	}
}

// Test DPT 7.010 with values within range
func TestDPT_7010(t *testing.T) {
	var buf []byte
	var src, dst DPT_7010

	for i := 1; i <= 10; i++ {
		value := uint16(rand.Uint32() % math.MaxUint16)

		// Pack and unpack to test value
		src = DPT_7010(value)
		if uint16(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_7010! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if uint16(dst) != value {
			t.Errorf("Value \"%s\" after pack/unpack different from Original value. Was \"%v\"", dst, value)
		}
	}
}

// Test DPT 7.011 (mm) with values within range
func TestDPT_7011(t *testing.T) {
	var buf []byte
	var src, dst DPT_7011

	for i := 1; i <= 10; i++ {
		value := uint16(rand.Uint32() % math.MaxUint16)

		// Pack and unpack to test value
		src = DPT_7011(value)
		if uint16(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_7011! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if uint16(dst) != value {
			t.Errorf("Value \"%s\" after pack/unpack different from Original value. Was \"%v\"", dst, value)
		}
	}
}

// Test DPT 7.012 (mA) with values within range
func TestDPT_7012(t *testing.T) {
	var buf []byte
	var src, dst DPT_7012

	for i := 1; i <= 10; i++ {
		value := uint16(rand.Uint32() % math.MaxUint16)

		// Pack and unpack to test value
		src = DPT_7012(value)
		if uint16(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_7012! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if uint16(dst) != value {
			t.Errorf("Value \"%s\" after pack/unpack different from Original value. Was \"%v\"", dst, value)
		}
	}
}

// Test DPT 7.013 (lux) with values within range
func TestDPT_7013(t *testing.T) {
	var buf []byte
	var src, dst DPT_7013

	for i := 1; i <= 10; i++ {
		value := uint16(rand.Uint32() % math.MaxUint16)

		// Pack and unpack to test value
		src = DPT_7013(value)
		if uint16(src) != value {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_7013! Has value \"%s\".", value, src)
		}
		buf = src.Pack()
		dst.Unpack(buf)
		if uint16(dst) != value {
			t.Errorf("Value \"%s\" after pack/unpack different from Original value. Was \"%v\"", dst, value)
		}
	}
}

func TestDPT_7006_Unit(t *testing.T) {
	value := DPT_7006(90)

	if got, want := value.Unit(), "min"; got != want {
		t.Errorf("Unit() = %q, want %q", got, want)
	}
	if got, want := value.String(), "90 min"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}
