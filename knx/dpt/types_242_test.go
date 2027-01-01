package dpt

import (
	"fmt"
	"reflect"
	"testing"
)

func TestDPT_242600(t *testing.T) {
	var buf []byte
	var dst DPT_242600
	sources := []DPT_242600{
		{X: 0, Y: 0, YBrightness: 1, ColorValid: true, BrightnessValid: true},
		{X: 65535, Y: 1, YBrightness: 255, ColorValid: true, BrightnessValid: true},
		{X: 32767, Y: 32767, YBrightness: 127, ColorValid: true, BrightnessValid: true},
		{X: 6553, Y: 58981, YBrightness: 127, ColorValid: true, BrightnessValid: true},
	}

	for _, src := range sources {
		buf = src.Pack()
		err := dst.Unpack(buf)

		if err != nil {
			t.Error(err)
		}

		if !reflect.DeepEqual(src, dst) {
			fmt.Printf("%+v\n", src)
			fmt.Printf("%+v\n", dst)
			t.Errorf("Value \"%s\" after pack/unpack for DPT_242600 differs. Original value was \"%v\"!", dst, src)
		}
	}
}

// The final byte of DPT 242.600 is r6B2: the six high bits are zero.
func TestDPT_242600ReservedBits(t *testing.T) {
	initial := DPT_242600{
		X: 1, Y: 2, YBrightness: 3, ColorValid: true, BrightnessValid: true,
	}
	for raw := 0; raw <= 255; raw++ {
		data := []byte{0, 0x12, 0x34, 0x56, 0x78, 0x9a, byte(raw)}
		dst := initial
		err := dst.Unpack(data)
		if raw > 3 {
			if err == nil || err.Error() != "unpackB2: "+ErrBadReservedBits.Error() {
				t.Errorf("payload %02x: expected reserved-bits error, got %v", raw, err)
			}
			if dst != initial {
				t.Errorf("payload %02x: rejected value changed datapoint to %+v", raw, dst)
			}
			continue
		}
		if err != nil {
			t.Errorf("payload %02x: %v", raw, err)
			continue
		}
		// Preserve the existing interpretation of the two low bits.
		want := DPT_242600{
			X: 0x1234, Y: 0x5678, YBrightness: 0x9a,
			ColorValid: raw&1 != 0, BrightnessValid: raw&2 != 0,
		}
		if dst != want {
			t.Errorf("payload %02x: got %+v, want %+v", raw, dst, want)
		}
		if packed := dst.Pack(); !reflect.DeepEqual(packed, data) {
			t.Errorf("payload %02x: repacked as %x, want %x", raw, packed, data)
		}
	}
}
