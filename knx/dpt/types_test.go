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

func get_float_quantization_error(value, resolution float32, mantis int) float32 {
	// Calculate the exponent for the magnitude of the value given the mantis and value resolution
	value_m := math.Abs(float64(value)) / (float64(resolution) * float64(mantis))
	value_exp := math.Ceil(math.Log2(value_m))
	if value_exp < 0 {
		value_exp = 0
	}

	// One step is the worst quantization error: the mantis can be off by one
	return float32(math.Pow(2, value_exp)) * resolution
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

func TestGetFloatQuantizationError(t *testing.T) {
	// The tolerance is one step of the format, also for negative values.
	assert.InDelta(t, 0.08, float64(get_float_quantization_error(100, 0.01, 2047)), 1e-6)
	assert.InDelta(t, 0.08, float64(get_float_quantization_error(-100, 0.01, 2047)), 1e-6)
	assert.InDelta(t, 0.01, float64(get_float_quantization_error(0, 0.01, 2047)), 1e-6)
}
