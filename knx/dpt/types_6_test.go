// Copyright 2022 Dominik Dumont.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"reflect"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestDPT_6010(t *testing.T) {
	knxValue := []byte{0, 42}
	dptValue := DPT_6010(42)

	var tmpDPT DPT_6010
	assert.NoError(t, tmpDPT.Unpack(knxValue))
	assert.Equal(t, dptValue, tmpDPT)

	assert.Equal(t, knxValue, dptValue.Pack())

	assert.Equal(t, "42 counter pulses", dptValue.String())
}

func TestDPT_6001(t *testing.T) {
	datapointSpec{
		name: "6.001",
		kind: reflect.Int8,
		unit: "%",
		examples: []datapointExample{
			{int8(-128), []byte{0, 0x80}, "-128%"},
			{int8(-5), []byte{0, 0xFB}, "-5%"},
			{int8(0), []byte{0, 0x00}, "0%"},
			{int8(127), []byte{0, 0x7F}, "127%"},
		},
	}.check(t)
}
