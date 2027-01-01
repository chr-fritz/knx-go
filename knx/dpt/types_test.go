// Copyright 2017 Ole Krüger.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"fmt"
	"math"
	"reflect"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

// Define epsilon constant for floating point checks
const epsilon = 1e-3

func abs(x float32) float32 {
	if x < 0.0 {
		return -x
	}
	return x
}

// get_float_quantization_error returns the distance between two steps at the value.
func get_float_quantization_error(value, resolution float32, mantis int) float32 {
	// The two's complement of the mantissa reaches one step further below zero.
	if value < 0 {
		mantis++
	}

	value_m := abs(value) / (resolution * float32(mantis))

	// The exponent is never negative, so small values have the full resolution.
	value_exp := max(math.Ceil(math.Log2(float64(value_m))), 0)

	return float32(math.Pow(2, value_exp)) * resolution
}

func Test_get_float_quantization_error(t *testing.T) {
	tests := []struct {
		value float32
		step  float32
	}{
		{-671088.64, 327.68},
		{-670000, 327.68},
		{-100, 0.08},
		{-20.6, 0.02},
		{-20.48, 0.01},
		{-1, 0.01},
		{0, 0.01},
		{0.004, 0.01},
		{1, 0.01},
		{20.4, 0.01},
		{20.6, 0.02},
		{100, 0.08},
		{670000, 327.68},
	}
	for _, tt := range tests {
		t.Run(fmt.Sprint(tt.value), func(t *testing.T) {
			assert.InEpsilon(t, tt.step, get_float_quantization_error(tt.value, 0.01, 2047), 1e-6)
		})
	}
}

// datapointSpec describes a datapoint type as the KNX standard defines it. The
// type is named by its number, so that a missing type fails an assertion and
// not the compilation of the package.
type datapointSpec struct {
	name     string
	kind     reflect.Kind
	unit     string
	examples []datapointExample
}

// datapointExample is a value together with its complete payload and its text.
type datapointExample struct {
	value any
	data  []byte
	text  string
}

func (s datapointSpec) check(t *testing.T) {
	t.Helper()

	d := produceDatapoint(t, s.name)
	goType := "DPT_" + strings.ReplaceAll(s.name, ".", "")

	assert.Equal(t, goType, reflect.TypeOf(d).Elem().Name())
	assert.Contains(t, ListSupportedTypes(), s.name)
	assert.Equal(t, s.kind, reflect.TypeOf(d).Elem().Kind())
	assert.Equal(t, s.unit, d.Unit())

	for _, example := range s.examples {
		t.Run(example.text, func(t *testing.T) { example.check(t, s.name) })
	}

	s.checkInvalidLengths(t)
}

func (s datapointSpec) checkInvalidLengths(t *testing.T) {
	t.Helper()

	preset := s.examples[len(s.examples)-1]
	assert.NotZero(t, preset.value, "a zeroed value must differ from the preset")

	validLength := len(preset.data)
	for length := range validLength + 2 {
		if length == validLength {
			continue
		}
		t.Run(fmt.Sprintf("%d bytes", length), func(t *testing.T) {
			d := datapointOf(t, s.name, preset.value)

			assert.ErrorIs(t, d.Unpack(make([]byte, length)), ErrInvalidLength)
			assert.Equal(t, preset.value, datapointNumber(d, reflect.TypeOf(preset.value)))
		})
	}
}

func (e datapointExample) check(t *testing.T, name string) {
	t.Helper()

	unpacked := produceDatapoint(t, name)
	assert.NoError(t, unpacked.Unpack(e.data))
	assert.Equal(t, e.value, datapointNumber(unpacked, reflect.TypeOf(e.value)))

	d := datapointOf(t, name, e.value)
	assert.Equal(t, e.data, d.Pack())
	assert.Equal(t, e.text, d.String())
}

func produceDatapoint(t *testing.T, name string) Datapoint {
	t.Helper()

	d, ok := Produce(name)
	if !assert.True(t, ok, "DPT %s is not registered", name) {
		t.FailNow()
	}

	return d
}

func datapointOf(t *testing.T, name string, value any) Datapoint {
	t.Helper()

	d := produceDatapoint(t, name)
	target := reflect.ValueOf(d).Elem()
	target.Set(reflect.ValueOf(value).Convert(target.Type()))

	return d
}

func datapointNumber(d Datapoint, as reflect.Type) any {
	return reflect.ValueOf(d).Elem().Convert(as).Interface()
}
