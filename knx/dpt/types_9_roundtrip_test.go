// Copyright 2027 APplays-dev.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"math"

	"github.com/stretchr/testify/assert"
)

func TestDPT_9xxx_RoundTrip(t *testing.T) {
	limits := map[string][2]float32{
		"9.001": {-273, 670760},
		"9.002": {-670760, 670760},
		"9.003": {-670760, 670760},
		"9.004": {0, 670760},
		"9.005": {0, 670760},
		"9.006": {0, 670760},
		"9.007": {0, 670760},
		"9.008": {0, 670760},
		"9.009": {-671088.64, 670433.28},
		"9.010": {-670760, 670760},
		"9.011": {-670760, 670760},
		"9.020": {-670760, 670760},
		"9.021": {-670760, 670760},
		"9.022": {-670760, 670760},
		"9.023": {-670760, 670760},
		"9.024": {-670760, 670760},
		"9.025": {-670760, 670760},
		"9.026": {-670760, 670760},
		"9.027": {-459.6, 670760},
		"9.028": {0, 670760},
		"9.029": {0, 670760},
		"9.030": {0, 670433.28},
		"9.031": {0, 670433.28},
	}

	for _, name := range ListSupportedTypes() {
		if !strings.HasPrefix(name, "9.") {
			continue
		}

		t.Run(name, func(t *testing.T) {
			d := produceDatapoint(t, name)
			limit, ok := limits[name]
			if !assert.True(t, ok, "DPT %s has no expected range in this test", name) {
				return
			}

			if err := d.Unpack([]byte{0, 0x7F, 0xFF}); err == nil {
				t.Fatal("reserved value 7FFF was accepted")
			}

			for raw := range 0x10000 {
				data := packU16(uint16(raw))
				err := d.Unpack(data)
				var value float32
				if err := unpackF16(data, &value); err != nil {
					t.Fatalf("unpackF16(% X): %v", data, err)
				}
				wantRejected := value < limit[0] || value > limit[1]
				if wantRejected {
					if err == nil {
						t.Fatalf("Unpack(% X) = %v, want out-of-range error", data, value)
					}
					continue
				}
				if err != nil {
					t.Fatalf("Unpack(% X) = %v, want accepted: %v", data, value, err)
				}

				want := reflect.ValueOf(d).Elem().Float()

				if err := d.Unpack(d.Pack()); err != nil {
					t.Fatalf("Unpack(Pack(Unpack(% X))): %v", data, err)
				}

				if got := reflect.ValueOf(d).Elem().Float(); got != want {
					t.Fatalf("Unpack(Pack(Unpack(% X))) = %v, want %v", data, got, want)
				}
			}
		})
	}
}

func TestDPT_9xxx_Pack_NaN(t *testing.T) {
	for _, name := range ListSupportedTypes() {
		if !strings.HasPrefix(name, "9.") {
			continue
		}

		t.Run(name, func(t *testing.T) {
			d := produceDatapoint(t, name)
			reflect.ValueOf(d).Elem().SetFloat(float64(math.NaN()))

			assert.Equal(t, []byte{0, 0, 0}, d.Pack())
		})
	}
}

func TestDPT_9002_Pack_RoundsToNearestStep(t *testing.T) {
	tests := []struct {
		value float32
		want  []byte
	}{
		{16.05, []byte{0, 0x06, 0x45}},
		{-16.05, []byte{0, 0x81, 0xBB}},
		{81.89, []byte{0, 0x17, 0xFF}},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.want, DPT_9002(tt.value).Pack(), "value %v", tt.value)
	}
}

func TestDPT_9xxx_Pack_Limits(t *testing.T) {
	assert.Equal(t, []byte{0, 0x7F, 0xFE}, DPT_9009(670433.28).Pack())
	assert.Equal(t, []byte{0, 0x7F, 0xFE}, DPT_9002(670760).Pack())
	assert.Equal(t, []byte{0, 0x7F, 0xFE}, DPT_9002(700000).Pack())
	assert.Equal(t, []byte{0, 0xF8, 0x02}, DPT_9002(-670760).Pack())
	assert.Equal(t, []byte{0, 0xF8, 0x02}, DPT_9002(-700000).Pack())
	assert.Equal(t, []byte{0, 0x00, 0x00}, DPT_9004(-1).Pack())
}

func TestDPT_9_FlowAndConcentrationTypes_Pack(t *testing.T) {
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
