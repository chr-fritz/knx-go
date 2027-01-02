// Copyright 2017 Ole Krüger.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"fmt"
	"math"
)

// packScaledU8 encodes a value as the nearest of the 255 steps between 0 and highest,
// limited to that range.
func packScaledU8(value float32, highest float64) []byte {
	steps := math.Round(float64(value) * 255 / highest)
	// NaN passes through min and max, and its conversion to an integer depends on the platform.
	if math.IsNaN(steps) {
		return packU8(0)
	}

	return packU8(uint8(min(max(steps, 0), 255)))
}

// DPT_5001 represents DPT 5.001 / Scaling.
type DPT_5001 float32

func (d DPT_5001) Pack() []byte {
	return packScaledU8(float32(d), 100)
}

func (d *DPT_5001) Unpack(data []byte) error {
	var value uint8
	if err := unpackU8(data, &value); err != nil {
		return err
	}

	*d = DPT_5001(value) / 2.55

	return nil
}

func (d DPT_5001) Unit() string {
	return "%"
}

func (d DPT_5001) String() string {
	return fmt.Sprintf("%.2f%%", float32(d))
}

// DPT_5003 represents DPT 5.003 / Angle.
type DPT_5003 float32

func (d DPT_5003) Pack() []byte {
	return packScaledU8(float32(d), 360)
}

func (d *DPT_5003) Unpack(data []byte) error {
	var value uint8
	if err := unpackU8(data, &value); err != nil {
		return err
	}

	*d = DPT_5003(value) * 360 / 255

	return nil
}

func (d DPT_5003) Unit() string {
	return "°"
}

func (d DPT_5003) String() string {
	return fmt.Sprintf("%.2f°", float32(d))
}

// DPT_5004 represents DPT 5.004 / Percent_U8.
type DPT_5004 uint8

func (d DPT_5004) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_5004) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_5004) Unit() string {
	return "%"
}

func (d DPT_5004) String() string {
	return fmt.Sprintf("%.2f%%", float32(d))
}

// DPT_5005 represents DPT 5.005 / Ratio (0..255).
type DPT_5005 uint8

func (d DPT_5005) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_5005) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_5005) Unit() string {
	return ""
}

func (d DPT_5005) String() string {
	return fmt.Sprintf("%d", uint8(d))
}

// DPT_5006 represents DPT 5.006 / Tariff (0..254).
type DPT_5006 uint8

func (d DPT_5006) Pack() []byte {
	return packU8(min(uint8(d), 254))
}

func (d *DPT_5006) Unpack(data []byte) error {
	var value uint8
	if err := unpackU8(data, &value); err != nil {
		return err
	}

	// The KNX master data limits the tariff to 254.
	if value > 254 {
		return fmt.Errorf("tariff \"%d\" outside range [0, 254]", value)
	}

	*d = DPT_5006(value)

	return nil
}

func (d DPT_5006) Unit() string {
	return ""
}

func (d DPT_5006) String() string {
	return fmt.Sprintf("%d", uint8(d))
}

// DPT_5010 represents DPT 5.010 / Value_1_Ucount.
type DPT_5010 uint8

func (d DPT_5010) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_5010) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_5010) Unit() string {
	return "counter pulses"
}

func (d DPT_5010) String() string {
	return fmt.Sprintf("%d counter pulses", uint8(d))
}

// DPT_5100 represents DPT 5.100 / FanStage.
type DPT_5100 uint8

func (d DPT_5100) Pack() []byte {
	return packU8(uint8(d))
}

func (d *DPT_5100) Unpack(data []byte) error {
	return unpackU8(data, (*uint8)(d))
}

func (d DPT_5100) Unit() string {
	return "fan stage"
}

func (d DPT_5100) String() string {
	return fmt.Sprintf("%d fan stage", uint8(d))
}
