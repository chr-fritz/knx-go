// Copyright 2017 Ole Krüger.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"fmt"
	"math"
)

// DPT_8001 represents DPT 8.001 / Counter.
type DPT_8001 int16

func (d DPT_8001) Pack() []byte {
	return packV16(int16(d))
}

func (d *DPT_8001) Unpack(data []byte) error {
	return unpackV16(data, (*int16)(d))
}

func (d DPT_8001) Unit() string {
	return "pulses"
}

func (d DPT_8001) String() string {
	return fmt.Sprintf("%d pulses", int16(d))
}

// DPT_8002 represents DPT 8.002 / delta time ms.
type DPT_8002 int16

func (d DPT_8002) Pack() []byte {
	return packV16(int16(d))
}

func (d *DPT_8002) Unpack(data []byte) error {
	return unpackV16(data, (*int16)(d))
}

func (d DPT_8002) Unit() string {
	return "ms"
}

func (d DPT_8002) String() string {
	return fmt.Sprintf("%d ms", int16(d))
}

// packStepsV16 encodes a value as the nearest number of steps, limited to the range from
// math.MinInt16 to highest.
func packStepsV16(value float32, stepsPerUnit, highest float64) []byte {
	steps := math.Round(float64(value) * stepsPerUnit)

	// NaN passes through min and max, and its conversion to an integer depends on the platform.
	if math.IsNaN(steps) {
		return packV16(0)
	}

	return packV16(int16(min(max(steps, math.MinInt16), highest)))
}

// DPT_8003 represents DPT 8.003 / delta time in seconds, in steps of 10 ms (range -327.68 s ... 327.67 s)
type DPT_8003 float32

func (d DPT_8003) Pack() []byte {
	return packStepsV16(float32(d), 100, math.MaxInt16)
}

func (d *DPT_8003) Unpack(data []byte) error {
	var value int16

	if err := unpackV16(data, &value); err != nil {
		return err
	}

	*d = DPT_8003(float32(value) / 100)

	return nil
}

func (d DPT_8003) Unit() string {
	return "s"
}

func (d DPT_8003) String() string {
	return fmt.Sprintf("%f s", d)
}

// DPT_8004 represents DPT 8.004 / delta time in seconds, in steps of 100 ms (range -3276.8 s ... 3276.7 s)
type DPT_8004 float32

func (d DPT_8004) Pack() []byte {
	return packStepsV16(float32(d), 10, math.MaxInt16)
}

func (d *DPT_8004) Unpack(data []byte) error {
	var value int16

	if err := unpackV16(data, &value); err != nil {
		return err
	}

	*d = DPT_8004(float32(value) / 10)

	return nil
}

func (d DPT_8004) Unit() string {
	return "s"
}

func (d DPT_8004) String() string {
	return fmt.Sprintf("%f s", d)
}

// DPT_8005 represents DPT 8.005 / delta time seconds
type DPT_8005 int16

func (d DPT_8005) Pack() []byte {
	return packV16(int16(d))
}

func (d *DPT_8005) Unpack(data []byte) error {
	return unpackV16(data, (*int16)(d))
}

func (d DPT_8005) Unit() string {
	return "s"
}

func (d DPT_8005) String() string {
	return fmt.Sprintf("%d s", int16(d))
}

// DPT_8006 represents DPT 8.006 / delta time minutes
type DPT_8006 int16

func (d DPT_8006) Pack() []byte {
	return packV16(int16(d))
}

func (d *DPT_8006) Unpack(data []byte) error {
	return unpackV16(data, (*int16)(d))
}

func (d DPT_8006) Unit() string {
	return "min"
}

func (d DPT_8006) String() string {
	return fmt.Sprintf("%d min", int16(d))
}

// DPT_8007 represents DPT 8.007 / delta time hours
type DPT_8007 int16

func (d DPT_8007) Pack() []byte {
	return packV16(int16(d))
}

func (d *DPT_8007) Unpack(data []byte) error {
	return unpackV16(data, (*int16)(d))
}

func (d DPT_8007) Unit() string {
	return "h"
}

func (d DPT_8007) String() string {
	return fmt.Sprintf("%d h", int16(d))
}

// DPT_8010 represents DPT 8.010 / percentage difference, in steps of 0.01 % (range -327.68 % ... 327.66 %).
// The value 327.67 denotes invalid data.
type DPT_8010 float32

func (d DPT_8010) Pack() []byte {
	// The KNX standard reserves 7FFF for invalid data, which must stay invalid when it is sent again.
	if d == 327.67 {
		return packV16(math.MaxInt16)
	}

	return packStepsV16(float32(d), 100, math.MaxInt16-1)
}

func (d *DPT_8010) Unpack(data []byte) error {
	var value int16

	if err := unpackV16(data, &value); err != nil {
		return err
	}

	*d = DPT_8010(float32(value) / 100)

	return nil
}

func (d DPT_8010) Unit() string {
	return "%"
}

func (d DPT_8010) String() string {
	return fmt.Sprintf("%f %%", d)
}

// DPT_8011 represents DPT 8.011 / Rotation angle °.
type DPT_8011 int16

func (d DPT_8011) Pack() []byte {
	return packV16(int16(d))
}

func (d *DPT_8011) Unpack(data []byte) error {
	return unpackV16(data, (*int16)(d))
}

func (d DPT_8011) Unit() string {
	return "°"
}

func (d DPT_8011) String() string {
	return fmt.Sprintf("%d °", int16(d))
}

// DPT_8012 represents DPT 8.012 / Length m.
type DPT_8012 int16

func (d DPT_8012) Pack() []byte {
	return packV16(int16(d))
}

func (d *DPT_8012) Unpack(data []byte) error {
	return unpackV16(data, (*int16)(d))
}

func (d DPT_8012) Unit() string {
	return "m"
}

func (d DPT_8012) String() string {
	return fmt.Sprintf("%d m", int16(d))
}
