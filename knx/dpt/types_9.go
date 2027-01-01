// Copyright 2017 Ole Krüger.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"fmt"
)

const (
	minF16Value = -671088.64

	// The KNX master data ends the ranges one step below the largest number of the format.
	maxF16Value = 670433.28
)

// DPT_9001 represents DPT 9.001 / Temperature °C.
type DPT_9001 float32

func (d DPT_9001) Pack() []byte {
	return packF16(max(float32(d), -273))
}

func (d *DPT_9001) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), -273, maxF16Value)
}

func (d DPT_9001) Unit() string {
	return "°C"
}

func (d DPT_9001) String() string {
	return fmt.Sprintf("%.2f °C", float32(d))
}

// DPT_9002 represents DPT 9.002 / Temperature K.
type DPT_9002 float32

func (d DPT_9002) Pack() []byte {
	return packF16(float32(d))
}

func (d *DPT_9002) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), minF16Value, maxF16Value)
}

func (d DPT_9002) Unit() string {
	return "K"
}

func (d DPT_9002) String() string {
	return fmt.Sprintf("%.2f K", float32(d))
}

// DPT_9003 represents DPT 9.003 / Temperature K/h.
type DPT_9003 float32

func (d DPT_9003) Pack() []byte {
	return packF16(float32(d))
}

func (d *DPT_9003) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), minF16Value, maxF16Value)
}

func (d DPT_9003) Unit() string {
	return "K/h"
}

func (d DPT_9003) String() string {
	return fmt.Sprintf("%.2f K/h", float32(d))
}

// DPT_9004 represents DPT 9.004 / Illumination lux.
type DPT_9004 float32

func (d DPT_9004) Pack() []byte {
	return packF16(max(float32(d), 0))
}

func (d *DPT_9004) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), 0, maxF16Value)
}

func (d DPT_9004) Unit() string {
	return "lux"
}

func (d DPT_9004) String() string {
	return fmt.Sprintf("%.2f lux", float32(d))
}

// DPT_9005 represents DPT 9.005 / Wind Speed m/s.
type DPT_9005 float32

func (d DPT_9005) Pack() []byte {
	return packF16(max(float32(d), 0))
}

func (d *DPT_9005) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), 0, maxF16Value)
}

func (d DPT_9005) Unit() string {
	return "m/s"
}

func (d DPT_9005) String() string {
	return fmt.Sprintf("%.2f m/s", float32(d))
}

// DPT_9006 represents DPT 9.006 / Pressure Pa.
type DPT_9006 float32

func (d DPT_9006) Pack() []byte {
	return packF16(max(float32(d), 0))
}

func (d *DPT_9006) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), 0, maxF16Value)
}

func (d DPT_9006) Unit() string {
	return "Pa"
}

func (d DPT_9006) String() string {
	return fmt.Sprintf("%.2f Pa", float32(d))
}

// DPT_9007 represents DPT 9.007 / Humidity %
type DPT_9007 float32

func (d DPT_9007) Pack() []byte {
	return packF16(max(float32(d), 0))
}

func (d *DPT_9007) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), 0, maxF16Value)
}

func (d DPT_9007) Unit() string {
	return "%"
}

func (d DPT_9007) String() string {
	return fmt.Sprintf("%.2f %%", float32(d))
}

// DPT_9008 represents DPT 9.008 / Air quality ppm
type DPT_9008 float32

func (d DPT_9008) Pack() []byte {
	return packF16(max(float32(d), 0))
}

func (d *DPT_9008) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), 0, maxF16Value)
}

func (d DPT_9008) Unit() string {
	return "ppm"
}

func (d DPT_9008) String() string {
	return fmt.Sprintf("%.2f ppm", float32(d))
}

// DPT_9009 represents DPT 9.009 / Air flow m³/h.
type DPT_9009 float32

func (d DPT_9009) Pack() []byte {
	return packF16(float32(d))
}

func (d *DPT_9009) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), minF16Value, maxF16Value)
}

func (d DPT_9009) Unit() string {
	return "m³/h"
}

func (d DPT_9009) String() string {
	return fmt.Sprintf("%.2f m³/h", float32(d))
}

// DPT_9010 represents DPT 9.010 / Time s.
type DPT_9010 float32

func (d DPT_9010) Pack() []byte {
	return packF16(float32(d))
}

func (d *DPT_9010) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), minF16Value, maxF16Value)
}

func (d DPT_9010) Unit() string {
	return "s"
}

func (d DPT_9010) String() string {
	return fmt.Sprintf("%.2f s", float32(d))
}

// DPT_9011 represents DPT 9.011 / Time ms.
type DPT_9011 float32

func (d DPT_9011) Pack() []byte {
	return packF16(float32(d))
}

func (d *DPT_9011) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), minF16Value, maxF16Value)
}

func (d DPT_9011) Unit() string {
	return "ms"
}

func (d DPT_9011) String() string {
	return fmt.Sprintf("%.2f ms", float32(d))
}

// DPT_9020 represents DPT 9.020 / Volt mV.
type DPT_9020 float32

func (d DPT_9020) Pack() []byte {
	return packF16(float32(d))
}

func (d *DPT_9020) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), minF16Value, maxF16Value)
}

func (d DPT_9020) Unit() string {
	return "mV"
}

func (d DPT_9020) String() string {
	return fmt.Sprintf("%.2f mV", float32(d))
}

// DPT_9021 represents DPT 9.021 / Current mA.
type DPT_9021 float32

func (d DPT_9021) Pack() []byte {
	return packF16(float32(d))
}

func (d *DPT_9021) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), minF16Value, maxF16Value)
}

func (d DPT_9021) Unit() string {
	return "mA"
}

func (d DPT_9021) String() string {
	return fmt.Sprintf("%.2f mA", float32(d))
}

// DPT_9022 represents DPT 9.022 / Power Density W/m2.
type DPT_9022 float32

func (d DPT_9022) Pack() []byte {
	return packF16(float32(d))
}

func (d *DPT_9022) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), minF16Value, maxF16Value)
}

func (d DPT_9022) Unit() string {
	return "W/m2"
}

func (d DPT_9022) String() string {
	return fmt.Sprintf("%.2f W/m2", float32(d))
}

// DPT_9023 represents DPT 9.023 / Kelvin per Percent K/%.
type DPT_9023 float32

func (d DPT_9023) Pack() []byte {
	return packF16(float32(d))
}

func (d *DPT_9023) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), minF16Value, maxF16Value)
}

func (d DPT_9023) Unit() string {
	return "K/%"
}

func (d DPT_9023) String() string {
	return fmt.Sprintf("%.2f K/%%", float32(d))
}

// DPT_9024 represents DPT 9.024 / Power kW.
type DPT_9024 float32

func (d DPT_9024) Pack() []byte {
	return packF16(float32(d))
}

func (d *DPT_9024) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), minF16Value, maxF16Value)
}

func (d DPT_9024) Unit() string {
	return "kW"
}

func (d DPT_9024) String() string {
	return fmt.Sprintf("%.2f kW", float32(d))
}

// DPT_9025 represents DPT 9.025 / Volume Flow l/h.
type DPT_9025 float32

func (d DPT_9025) Pack() []byte {
	return packF16(float32(d))
}

func (d *DPT_9025) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), minF16Value, maxF16Value)
}

func (d DPT_9025) Unit() string {
	return "l/h"
}

func (d DPT_9025) String() string {
	return fmt.Sprintf("%.2f l/h", float32(d))
}

// DPT_9026 represents DPT 9.026 / Rain amount l/m^2.
type DPT_9026 float32

func (d DPT_9026) Pack() []byte {
	return packF16(float32(d))
}

func (d *DPT_9026) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), minF16Value, maxF16Value)
}

func (d DPT_9026) Unit() string {
	return "l/m^2"
}

func (d DPT_9026) String() string {
	return fmt.Sprintf("%.2f l/m^2", float32(d))
}

// DPT_9027 represents DPT 9.027 / Temperature °F.
type DPT_9027 float32

func (d DPT_9027) Pack() []byte {
	return packF16(max(float32(d), -459.6))
}

func (d *DPT_9027) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), -459.6, maxF16Value)
}

func (d DPT_9027) Unit() string {
	return "°F"
}

func (d DPT_9027) String() string {
	return fmt.Sprintf("%.2f °F", float32(d))
}

// DPT_9028 represents DPT 9.028 / Wind Speed km/h.
type DPT_9028 float32

func (d DPT_9028) Pack() []byte {
	return packF16(max(float32(d), 0))
}

func (d *DPT_9028) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), 0, maxF16Value)
}

func (d DPT_9028) Unit() string {
	return "km/h"
}

func (d DPT_9028) String() string {
	return fmt.Sprintf("%.2f km/h", float32(d))
}

// DPT_9029 represents DPT 9.029 / Absolute air humidity g/m3.
type DPT_9029 float32

func (d DPT_9029) Pack() []byte {
	return packF16(max(float32(d), 0))
}

func (d *DPT_9029) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), 0, maxF16Value)
}

func (d DPT_9029) Unit() string {
	return "g/m³"
}

func (d DPT_9029) String() string {
	return fmt.Sprintf("%.2f g/m³", float32(d))
}

// DPT_9030 represents DPT 9.030 / Concentration µg/m³.
type DPT_9030 float32

func (d DPT_9030) Pack() []byte {
	return packF16(max(float32(d), 0))
}

func (d *DPT_9030) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), 0, maxF16Value)
}

func (d DPT_9030) Unit() string {
	return "µg/m³"
}

func (d DPT_9030) String() string {
	return fmt.Sprintf("%.2f µg/m³", float32(d))
}

// DPT_9031 represents DPT 9.031 / Coefficient.
type DPT_9031 float32

func (d DPT_9031) Pack() []byte {
	return packF16(max(float32(d), 0))
}

func (d *DPT_9031) Unpack(data []byte) error {
	return unpackF16InRange(data, (*float32)(d), 0, maxF16Value)
}

func (d DPT_9031) Unit() string {
	return ""
}

func (d DPT_9031) String() string {
	return fmt.Sprintf("%.2f", float32(d))
}
