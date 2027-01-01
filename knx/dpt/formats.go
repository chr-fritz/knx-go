// Copyright 2017 Ole Krüger.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
)

var (
	// ErrInvalidLength is returned when the application data has unexpected length.
	ErrInvalidLength = errors.New("given application data has invalid length")
	// ErrBadReservedBits is returned when reserved bits are populated. E.g. if bit number 5 of a r4B4 field is populated
	ErrBadReservedBits = errors.New("reserved bits in the input data have been populated")
)

func packB1(b bool) byte {
	if b {
		return 1
	}

	return 0
}

func unpackB1(data []byte, b *bool) error {
	if len(data) != 1 {
		return ErrInvalidLength
	}

	*b = data[0]&1 == 1

	return nil
}

func packB2(bs [2]bool) (b byte) {
	if bs[0] {
		b |= 1 << 0
	}

	if bs[1] {
		b |= 1 << 1
	}

	return
}

func unpackB2(data byte, b0 *bool, b1 *bool) error {
	if uint8(data) > 15 {
		return ErrBadReservedBits
	}

	*b0 = ((data >> 0) & 1) != 0
	*b1 = ((data >> 1) & 1) != 0

	return nil
}

func packB4(bs [4]bool) (b byte) {
	if bs[0] {
		b |= 1 << 0
	}

	if bs[1] {
		b |= 1 << 1
	}

	if bs[2] {
		b |= 1 << 2
	}

	if bs[3] {
		b |= 1 << 3
	}

	return
}

func unpackB4(data byte, b0 *bool, b1 *bool, b2 *bool, b3 *bool) error {
	if uint8(data) > 15 {
		return ErrBadReservedBits
	}

	*b0 = ((data >> 0) & 1) != 0
	*b1 = ((data >> 1) & 1) != 0
	*b2 = ((data >> 2) & 1) != 0
	*b3 = ((data >> 3) & 1) != 0

	return nil
}

// packF16 encodes a value as the nearest step of the format, limited to the range from
// minF16Value to maxF16Value.
func packF16(f float32) []byte {
	// NaN passes through min and max, and its conversion to an integer depends on the platform.
	if math.IsNaN(float64(f)) {
		return packU16(0)
	}

	hundredths := min(max(float64(f), minF16Value), maxF16Value) * 100
	mantissa := math.Round(hundredths)
	exp := 0

	for mantissa < -2048 || mantissa > 2047 {
		exp++
		// Rounding the rounded mantissa again could miss the nearest step.
		mantissa = math.Round(math.Ldexp(hundredths, -exp))
	}

	// The sign is bit 15 of the two's complement as well as of the format.
	signAndMantissa := uint16(int16(mantissa)) & 0x87FF

	return packU16(signAndMantissa | uint16(exp)<<11)
}

func unpackF16(data []byte, f *float32) error {
	if len(data) != 3 {
		return ErrInvalidLength
	}

	m := int(data[1]&7)<<8 | int(data[2])
	if data[1]&128 == 128 {
		m -= 2048
	}

	e := (data[1] >> 3) & 15

	*f = 0.01 * float32(m) * float32(uint(1)<<e)
	return nil
}

func unpackF16InRange(data []byte, f *float32, minimum, maximum float32) error {
	var value float32
	if err := unpackF16(data, &value); err != nil {
		return err
	}

	if value < minimum || value > maximum {
		return fmt.Errorf("value \"%.2f\" outside range [%.2f, %.2f]", value, minimum, maximum)
	}

	*f = value

	return nil
}

func packF32(f float32) []byte {
	buffer := []byte{0, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(buffer[1:], math.Float32bits(f))
	return buffer
}

func unpackF32(data []byte, f *float32) error {
	if len(data) != 5 {
		return ErrInvalidLength
	}
	*f = math.Float32frombits(binary.BigEndian.Uint32(data[1:]))
	return nil
}

func packU8(i uint8) []byte {
	return []byte{0, i}
}

func unpackU8(data []byte, i *uint8) error {
	if len(data) != 2 {
		return ErrInvalidLength
	}

	*i = uint8(data[1])

	return nil
}

func packU16(i uint16) []byte {
	buffer := []byte{0, 0, 0}
	binary.BigEndian.PutUint16(buffer[1:], i)
	return buffer
}

func unpackU16(data []byte, i *uint16) error {
	if len(data) != 3 {
		return ErrInvalidLength
	}
	*i = binary.BigEndian.Uint16(data[1:])
	return nil
}

func packU32(i uint32) []byte {
	buffer := []byte{0, 0, 0, 0, 0}
	binary.BigEndian.PutUint32(buffer[1:], i)
	return buffer
}

func unpackU32(data []byte, i *uint32) error {
	if len(data) != 5 {
		return ErrInvalidLength
	}
	*i = binary.BigEndian.Uint32(data[1:])
	return nil
}

func packV8(i int8) []byte {
	return []byte{0, byte(i)}
}

func unpackV8(data []byte, i *int8) error {
	if len(data) != 2 {
		return ErrInvalidLength
	}

	*i = int8(data[1])

	return nil
}

func packV16(i int16) []byte {
	b := make([]byte, 3)

	b[0] = 0
	b[1] = byte((i >> 8) & 0xff)
	b[2] = byte(i & 0xff)

	return b
}

func unpackV16(data []byte, i *int16) error {
	if len(data) != 3 {
		return ErrInvalidLength
	}

	*i = int16(data[1])<<8 | int16(data[2])

	return nil
}

func packV32(i int32) []byte {
	b := make([]byte, 5)

	b[0] = 0
	b[1] = byte((i >> 24) & 0xff)
	b[2] = byte((i >> 16) & 0xff)
	b[3] = byte((i >> 8) & 0xff)
	b[4] = byte(i & 0xff)

	return b
}

func unpackV32(data []byte, i *int32) error {
	if len(data) != 5 {
		return ErrInvalidLength
	}

	*i = int32(data[1])<<24 | int32(data[2])<<16 | int32(data[3])<<8 | int32(data[4])

	return nil
}

func packV64(i int64) []byte {
	buffer := make([]byte, 9)
	binary.BigEndian.PutUint64(buffer[1:], uint64(i))
	return buffer
}

func unpackV64(data []byte, i *int64) error {
	if len(data) != 9 {
		return ErrInvalidLength
	}

	*i = int64(binary.BigEndian.Uint64(data[1:]))

	return nil
}
