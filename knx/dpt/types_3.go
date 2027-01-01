// Copyright 2026 Christian Fritz.
// Licensed under the MIT license which can be found in the LICENSE file.

package dpt

import "fmt"

const (
	maxStepCode      = 7
	stepDirectionBit = 1 << 3
)

func packStep(step int8) []byte {
	step = min(max(step, -maxStepCode), maxStepCode)
	if step > 0 {
		return []byte{stepDirectionBit | byte(step)}
	}

	return []byte{byte(-step)}
}

func unpackStep(data []byte, step *int8) error {
	if len(data) != 1 {
		return ErrInvalidLength
	}

	if data[0] > stepDirectionBit|maxStepCode {
		return ErrBadReservedBits
	}

	*step = int8(data[0] & maxStepCode)
	if data[0]&stepDirectionBit == 0 {
		*step = -*step
	}

	return nil
}

func stepText(step int8, positive, negative string) string {
	if step > 0 {
		return fmt.Sprintf("%s %d", positive, step)
	}

	if step < 0 {
		// An int8 cannot hold the negation of -128.
		return fmt.Sprintf("%s %d", negative, -int(step))
	}

	return "Break"
}

// DPT_3007 represents DPT 3.007 / Control_Dimming. The number is the signed step code (-7..7): a
// positive one increases, a negative one decreases. 0 is a break, its direction is lost. The code n
// moves by 1/2^(n-1) of the range, so 1 is the largest step and 7 the smallest.
type DPT_3007 int8

func (d DPT_3007) Pack() []byte {
	return packStep(int8(d))
}

func (d *DPT_3007) Unpack(data []byte) error {
	return unpackStep(data, (*int8)(d))
}

func (d DPT_3007) Unit() string {
	return ""
}

func (d DPT_3007) String() string {
	return stepText(int8(d), "Increase", "Decrease")
}

// DPT_3008 represents DPT 3.008 / Control_Blinds. The number is the signed step code (-7..7): a
// positive one moves down, a negative one moves up. 0 is a break, its direction is lost. The code n
// moves by 1/2^(n-1) of the range, so 1 is the largest step and 7 the smallest.
type DPT_3008 int8

func (d DPT_3008) Pack() []byte {
	return packStep(int8(d))
}

func (d *DPT_3008) Unpack(data []byte) error {
	return unpackStep(data, (*int8)(d))
}

func (d DPT_3008) Unit() string {
	return ""
}

func (d DPT_3008) String() string {
	return stepText(int8(d), "Down", "Up")
}
