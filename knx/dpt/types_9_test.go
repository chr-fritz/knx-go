// Copyright 2017 Ole Krüger.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"math"
	"math/rand"

	"github.com/stretchr/testify/assert"
)

// Test DPT 9.001 (Temperature) with values within range
func TestDPT_9001(t *testing.T) {
	var buf []byte
	var src, dst DPT_9001

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * (maxF16Value - -273))
		value += -273

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9001(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9001! Has value \"%s\".", value, src)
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

// Test DPT 9.002 (Temperature) with values within range
func TestDPT_9002(t *testing.T) {
	var buf []byte
	var src, dst DPT_9002

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * (maxF16Value - minF16Value))
		value += minF16Value

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9002(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9002! Has value \"%s\".", value, src)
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

// Test DPT 9.003 (Temperature) with values within range
func TestDPT_9003(t *testing.T) {
	var buf []byte
	var src, dst DPT_9003

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * (maxF16Value - minF16Value))
		value += minF16Value

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9003(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9003! Has value \"%s\".", value, src)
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

// Test DPT 9.004 (Illumination) with values within range
func TestDPT_9004(t *testing.T) {
	var buf []byte
	var src, dst DPT_9004

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * maxF16Value)

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9004(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9004! Has value \"%s\".", value, src)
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

// Test DPT 9.005 (Wind Speed) with values within range
func TestDPT_9005(t *testing.T) {
	var buf []byte
	var src, dst DPT_9005

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * maxF16Value)

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9005(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9005! Has value \"%s\".", value, src)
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

// Test DPT 9.006 (Pressure) with values within range
func TestDPT_9006(t *testing.T) {
	var buf []byte
	var src, dst DPT_9006

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * maxF16Value)

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9006(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9006! Has value \"%s\".", value, src)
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

// Test DPT 9.007 (Humidity) with values within range
func TestDPT_9007(t *testing.T) {
	var buf []byte
	var src, dst DPT_9007

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * maxF16Value)

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9007(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9007! Has value \"%s\".", value, src)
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

// Test DPT 9.008 (Air quality) with values within range
func TestDPT_9008(t *testing.T) {
	var buf []byte
	var src, dst DPT_9008

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * maxF16Value)

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9008(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9008! Has value \"%s\".", value, src)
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

// Test DPT 9.010 (Time) with values within range
func TestDPT_9010(t *testing.T) {
	var buf []byte
	var src, dst DPT_9010

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * (maxF16Value - minF16Value))
		value += minF16Value

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9010(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9010! Has value \"%s\".", value, src)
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

// Test DPT 9.011 (Time) with values within range
func TestDPT_9011(t *testing.T) {
	var buf []byte
	var src, dst DPT_9011

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * (maxF16Value - minF16Value))
		value += minF16Value

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9011(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9011! Has value \"%s\".", value, src)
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

// Test DPT 9.020 (Volt) with values within range
func TestDPT_9020(t *testing.T) {
	var buf []byte
	var src, dst DPT_9020

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * (maxF16Value - minF16Value))
		value += minF16Value

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9020(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9020! Has value \"%s\".", value, src)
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

// Test DPT 9.021 (Current) with values within range
func TestDPT_9021(t *testing.T) {
	var buf []byte
	var src, dst DPT_9021

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * (maxF16Value - minF16Value))
		value += minF16Value

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9021(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9021! Has value \"%s\".", value, src)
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

// Test DPT 9.022 (Power Density) with values within range
func TestDPT_9022(t *testing.T) {
	var buf []byte
	var src, dst DPT_9022

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * (maxF16Value - minF16Value))
		value += minF16Value

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9022(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9022! Has value \"%s\".", value, src)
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

// Test DPT 9.023 (Kelvin per Percent) with values within range
func TestDPT_9023(t *testing.T) {
	var buf []byte
	var src, dst DPT_9023

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * (maxF16Value - minF16Value))
		value += minF16Value

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9023(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9023! Has value \"%s\".", value, src)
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

// Test DPT 9.024 (Power) with values within range
func TestDPT_9024(t *testing.T) {
	var buf []byte
	var src, dst DPT_9024

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * (maxF16Value - minF16Value))
		value += minF16Value

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9024(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9024! Has value \"%s\".", value, src)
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

// Test DPT 9.025 (Volume Flow) with values within range
func TestDPT_9025(t *testing.T) {
	var buf []byte
	var src, dst DPT_9025

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * (maxF16Value - minF16Value))
		value += minF16Value

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9025(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9025! Has value \"%s\".", value, src)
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

// Test DPT 9.026 (Rain amount) with values within range
func TestDPT_9026(t *testing.T) {
	var buf []byte
	var src, dst DPT_9026

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * (maxF16Value - minF16Value))
		value += minF16Value

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9026(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9026! Has value \"%s\".", value, src)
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

// Test DPT 9.027 (Temperature) with values within range
func TestDPT_9027(t *testing.T) {
	var buf []byte
	var src, dst DPT_9027

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * (maxF16Value - -459.6))
		value += -459.6

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9027(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9027! Has value \"%s\".", value, src)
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

// Test DPT 9.028 (Wind Speed) with values within range
func TestDPT_9028(t *testing.T) {
	var buf []byte
	var src, dst DPT_9028

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * maxF16Value)

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9028(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9028! Has value \"%s\".", value, src)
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

// Test DPT 9.029 (Absolute air humidity) with values within range
func TestDPT_9029(t *testing.T) {
	var buf []byte
	var src, dst DPT_9029

	for i := 1; i <= 10; i++ {
		value := rand.Float32()

		// Scale the random number to the given range
		value = float32(value * maxF16Value)

		// Calculate the quantization error we expect
		Q := get_float_quantization_error(value, 0.01, 2047)

		// Pack and unpack to test value
		src = DPT_9029(value)
		if abs(float32(src)-value) > epsilon {
			t.Errorf("Assignment of value \"%v\" failed for source of type DPT_9029! Has value \"%s\".", value, src)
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

func TestDPT_9023_Unit(t *testing.T) {
	value := DPT_9023(1.5)

	if got, want := value.Unit(), "K/%"; got != want {
		t.Errorf("Unit() = %q, want %q", got, want)
	}
	if got, want := value.String(), "1.50 K/%"; got != want {
		t.Errorf("String() = %q, want %q", got, want)
	}
}

func TestDPT_9_FlowAndConcentrationTypes(t *testing.T) {
	tests := []datapointSpec{
		{
			name: "9.009",
			kind: reflect.Float32,
			unit: "m³/h",
			examples: []datapointExample{
				{float32(-30), []byte{0, 0x8A, 0x24}, "-30.00 m³/h"},
				{float32(0), []byte{0, 0x00, 0x00}, "0.00 m³/h"},
				{float32(0.25), []byte{0, 0x00, 0x19}, "0.25 m³/h"},
				{float32(120), []byte{0, 0x1D, 0xDC}, "120.00 m³/h"},
			},
		},
		{
			name: "9.030",
			kind: reflect.Float32,
			unit: "µg/m³",
			examples: []datapointExample{
				{float32(0), []byte{0, 0x00, 0x00}, "0.00 µg/m³"},
				{float32(0.25), []byte{0, 0x00, 0x19}, "0.25 µg/m³"},
				{float32(120), []byte{0, 0x1D, 0xDC}, "120.00 µg/m³"},
			},
		},
		{
			name: "9.031",
			kind: reflect.Float32,
			unit: "",
			examples: []datapointExample{
				{float32(0), []byte{0, 0x00, 0x00}, "0.00"},
				{float32(0.25), []byte{0, 0x00, 0x19}, "0.25"},
				{float32(120), []byte{0, 0x1D, 0xDC}, "120.00"},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, tt.check)
	}
}

func TestDPT_9_FlowAndConcentrationTypes_Unpack_Limits(t *testing.T) {
	tests := []struct {
		name string
		data []byte
		want float32
	}{
		{"9.009", []byte{0, 0xF8, 0x00}, -671088.64},
		{"9.009", []byte{0, 0x7F, 0xFE}, 670433.28},
		{"9.030", []byte{0, 0x7F, 0xFE}, 670433.28},
		{"9.031", []byte{0, 0x7F, 0xFE}, 670433.28},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s % X", tt.name, tt.data), func(t *testing.T) {
			d := produceDatapoint(t, tt.name)

			assert.NoError(t, d.Unpack(tt.data))
			assert.Equal(t, tt.want, datapointNumber(d, reflect.TypeFor[float32]()))
		})
	}
}

func TestDPT_9_FlowAndConcentrationTypes_Unpack_OutOfRange(t *testing.T) {
	tests := []struct {
		name string
		data []byte
	}{
		{"9.009", []byte{0, 0x7F, 0xFF}},
		{"9.030", []byte{0, 0x7F, 0xFF}},
		{"9.030", []byte{0, 0x87, 0xFF}},
		{"9.030", []byte{0, 0xF8, 0x00}},
		{"9.031", []byte{0, 0x7F, 0xFF}},
		{"9.031", []byte{0, 0x87, 0xFF}},
		{"9.031", []byte{0, 0xF8, 0x00}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s % X", tt.name, tt.data), func(t *testing.T) {
			d := datapointOf(t, tt.name, float32(120))

			assert.Error(t, d.Unpack(tt.data))
			assert.Equal(t, float32(120), datapointNumber(d, reflect.TypeFor[float32]()))
		})
	}
}

func TestDPT_9_FlowAndConcentrationTypes_Pack_LimitsToRange(t *testing.T) {
	maximum := []byte{0, 0x7F, 0xFE}
	tests := []struct {
		name  string
		value float32
		want  []byte
	}{
		{"9.009", -700000, []byte{0, 0xF8, 0x00}},
		{"9.009", -671088.64, []byte{0, 0xF8, 0x00}},
		{"9.009", 670433.28, maximum},
		{"9.009", 700000, maximum},
		{"9.030", -0.01, []byte{0, 0x00, 0x00}},
		{"9.030", -700000, []byte{0, 0x00, 0x00}},
		{"9.030", 670433.28, maximum},
		{"9.030", 700000, maximum},
		{"9.031", -0.01, []byte{0, 0x00, 0x00}},
		{"9.031", -700000, []byte{0, 0x00, 0x00}},
		{"9.031", 670433.28, maximum},
		{"9.031", 700000, maximum},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%s %.2f", tt.name, tt.value), func(t *testing.T) {
			d := datapointOf(t, tt.name, tt.value)

			assert.Equal(t, tt.want, d.Pack())
		})
	}
}

const (
	// The raw value 7FFF denotes invalid data in every DPT 9.xxx.
	invalidF16 = 0x7FFF

	highestF16Hundredths = 67043328
	lowestF16Hundredths  = -67108864
)

// f16Type is a DPT 9.xxx and its lower limit in hundredths. Hundredths are exact
// integers, whereas float32 cannot represent most of the limits.
type f16Type struct {
	name   string
	lowest int
}

var f16Types = []f16Type{
	{"9.001", -27300},
	{"9.002", lowestF16Hundredths},
	{"9.003", lowestF16Hundredths},
	{"9.004", 0},
	{"9.005", 0},
	{"9.006", 0},
	{"9.007", 0},
	{"9.008", 0},
	{"9.009", lowestF16Hundredths},
	{"9.010", lowestF16Hundredths},
	{"9.011", lowestF16Hundredths},
	{"9.020", lowestF16Hundredths},
	{"9.021", lowestF16Hundredths},
	{"9.022", lowestF16Hundredths},
	{"9.023", lowestF16Hundredths},
	{"9.024", lowestF16Hundredths},
	{"9.025", lowestF16Hundredths},
	{"9.026", lowestF16Hundredths},
	{"9.027", -45960},
	{"9.028", 0},
	{"9.029", 0},
	{"9.030", 0},
	{"9.031", 0},
}

// f16Value is a value and the number Pack sends for it. The bytes are left open,
// because the format has several encodings for some numbers. No value lies
// halfway between two steps, because the rounding of a half is not specified.
type f16Value struct {
	value      float32
	hundredths int
}

func f16Hundredths(raw int) int {
	mantissa := raw & 0x7FF
	if raw&0x8000 != 0 {
		mantissa -= 2048
	}
	exponent := raw >> 11 & 15

	return mantissa << exponent
}

func f16Data(raw int) []byte {
	return []byte{0, byte(raw >> 8), byte(raw)}
}

func packedF16(t *testing.T, d Datapoint) int {
	t.Helper()

	data := d.Pack()
	if len(data) != 3 || data[0] != 0 {
		t.Fatalf("Pack() = % X, want a zero byte and two bytes of data", data)
	}

	return int(data[1])<<8 | int(data[2])
}

func (f f16Type) accepts(raw int) bool {
	return raw != invalidF16 && f16Hundredths(raw) >= f.lowest
}

func (f f16Type) checkPack(t *testing.T, tests []f16Value) {
	t.Helper()

	for _, tt := range tests {
		raw := packedF16(t, datapointOf(t, f.name, tt.value))
		if got := f16Hundredths(raw); got != tt.hundredths {
			t.Errorf("Pack() with %v sends %04X, %d hundredths, want %d", tt.value, raw, got, tt.hundredths)
		}
	}
}

func (f f16Type) checkEveryUnpack(t *testing.T) {
	t.Helper()

	for raw := range 1 << 16 {
		d := produceDatapoint(t, f.name)
		err := d.Unpack(f16Data(raw))
		if accepted := err == nil; accepted != f.accepts(raw) {
			t.Fatalf("Unpack(%04X) = %v, want accepted = %t", raw, err, f.accepts(raw))
		}
		if err != nil {
			continue
		}

		got := datapointNumber(d, reflect.TypeFor[float32]()).(float32)
		want := float32(f16Hundredths(raw)) / 100
		if abs(got-want) > abs(want)*1e-6 {
			t.Fatalf("Unpack(%04X) gives %v, want %v", raw, got, want)
		}
	}
}

func (f f16Type) checkEveryRoundTrip(t *testing.T) {
	t.Helper()

	for raw := range 1 << 16 {
		if !f.accepts(raw) {
			continue
		}

		d := produceDatapoint(t, f.name)
		if err := d.Unpack(f16Data(raw)); err != nil {
			t.Fatalf("Unpack(%04X) = %v", raw, err)
		}
		if packed := packedF16(t, d); f16Hundredths(packed) != f16Hundredths(raw) {
			t.Fatalf("Pack() after Unpack(%04X) = %04X, value %s", raw, packed, d)
		}
	}
}

var nearestPositiveF16 = []f16Value{
	{0.004, 0},
	{0.006, 1},
	{1.004, 100},
	{1.006, 101},
	{16.05, 1605},
	{20.474, 2047},
	{20.476, 2048},
	{20.505, 2050},
	{20.515, 2052},
	// Rounding to hundredths first gives 81.82, which is halfway.
	{81.816, 8180},
	{81.89, 8188},
	{81.91, 8192},
	{670200, 2045 << 15},
	{670300, 2046 << 15},
}

// Values from -273 up, which every type with negative values can send.
var nearestNegativeF16 = []f16Value{
	{-0.004, 0},
	{-0.006, -1},
	{-1.004, -100},
	{-1.006, -101},
	{-20.476, -2048},
	{-20.505, -2050},
	{-20.515, -2052},
	{-81.816, -8180},
	{-81.89, -8188},
	{-81.91, -8192},
	{-200.05, -20000},
	{-200.1, -20016},
}

func TestDPT_9_Types_Complete(t *testing.T) {
	var want, got []string
	for _, name := range ListSupportedTypes() {
		if strings.HasPrefix(name, "9.") {
			want = append(want, name)
		}
	}
	for _, f := range f16Types {
		got = append(got, f.name)
	}

	assert.ElementsMatch(t, want, got)
}

func TestDPT_9_Unpack_EveryRawValue(t *testing.T) {
	for _, f := range f16Types {
		t.Run(f.name, f.checkEveryUnpack)
	}
}

func TestDPT_9_Unpack_ErrorNamesMaximum(t *testing.T) {
	maximum := fmt.Sprintf("%.2f]", float32(highestF16Hundredths)/100)
	for _, f := range f16Types {
		t.Run(f.name, func(t *testing.T) {
			assert.ErrorContains(t, produceDatapoint(t, f.name).Unpack(f16Data(invalidF16)), maximum)
		})
	}
}

func TestDPT_9_RoundTrip_EveryRawValue(t *testing.T) {
	for _, f := range f16Types {
		t.Run(f.name, f.checkEveryRoundTrip)
	}
}

func TestDPT_9_Pack_Positive(t *testing.T) {
	for _, f := range f16Types {
		t.Run(f.name, func(t *testing.T) { f.checkPack(t, nearestPositiveF16) })
	}
}

func TestDPT_9_Pack_Negative(t *testing.T) {
	for _, f := range f16Types {
		if f.lowest == 0 {
			continue
		}
		t.Run(f.name, func(t *testing.T) { f.checkPack(t, nearestNegativeF16) })
	}
}

func TestDPT_9_Pack_NegativeNearLowestStep(t *testing.T) {
	for _, f := range f16Types {
		if f.lowest != lowestF16Hundredths {
			continue
		}
		t.Run(f.name, func(t *testing.T) {
			f.checkPack(t, []f16Value{
				{-670800, -2047 << 15},
				{-671000, -2048 << 15},
			})
		})
	}
}

func TestDPT_9_Pack_LimitsToMaximum(t *testing.T) {
	for _, f := range f16Types {
		t.Run(f.name, func(t *testing.T) {
			f.checkPack(t, []f16Value{
				{670433.28, highestF16Hundredths},
				{math.Nextafter32(670433.28, 700000), highestF16Hundredths},
				{670760, highestF16Hundredths},
				{670760.96, highestF16Hundredths},
				{700000, highestF16Hundredths},
				{math.MaxFloat32, highestF16Hundredths},
				{float32(math.Inf(1)), highestF16Hundredths},
			})
		})
	}
}

func TestDPT_9_Pack_LimitsToMinimum(t *testing.T) {
	// -273 and -459.6 are no steps of the format, the next steps above them are
	// -272.96 and -459.52.
	lowestSteps := map[int]int{
		0:                   0,
		-27300:              -27296,
		-45960:              -45952,
		lowestF16Hundredths: lowestF16Hundredths,
	}
	for _, f := range f16Types {
		t.Run(f.name, func(t *testing.T) {
			lowest := float32(f.lowest) / 100
			step := lowestSteps[f.lowest]
			f.checkPack(t, []f16Value{
				{lowest, step},
				{math.Nextafter32(lowest, -700000), step},
				{lowest - 27, step},
				{-700000, step},
				{-math.MaxFloat32, step},
				{float32(math.Inf(-1)), step},
			})
		})
	}
}

func TestDPT_9_Pack_NaN(t *testing.T) {
	for _, f := range f16Types {
		t.Run(f.name, func(t *testing.T) {
			f.checkPack(t, []f16Value{{float32(math.NaN()), 0}})
		})
	}
}

func TestDPT_9002_Pack_Bytes(t *testing.T) {
	tests := []struct {
		value float32
		want  []byte
	}{
		{16.05, []byte{0, 0x06, 0x45}},
		{81.89, []byte{0, 0x17, 0xFF}},
		{81.91, []byte{0, 0x1C, 0x00}},
		{670760, []byte{0, 0x7F, 0xFE}},
		{700000, []byte{0, 0x7F, 0xFE}},
		{-700000, []byte{0, 0xF8, 0x00}},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprintf("%.2f", tt.value), func(t *testing.T) {
			assert.Equal(t, tt.want, datapointOf(t, "9.002", tt.value).Pack())
		})
	}
}
