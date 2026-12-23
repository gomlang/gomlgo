package nativebridge

import (
	"math"
	"testing"
)

func compareExtremes[T ~float32 | ~float64, B uint32 | uint64](t *testing.T, values []B, value func(B) T, bits func(T) B, extreme func(T, T, bool) T) {
	t.Helper()
	for _, a := range values {
		for _, b := range values {
			x, y := value(a), value(b)
			low, high := extreme(x, y, true), extreme(x, y, false)
			if bits(low) != bits(min(x, y)) || bits(high) != bits(max(x, y)) {
				t.Fatalf("extremes for %x %x returned %x %x, want %x %x", a, b, bits(low), bits(high), bits(min(x, y)), bits(max(x, y)))
			}
			for _, c := range values {
				z := value(c)
				if bits(extreme(low, z, true)) != bits(min(x, y, z)) || bits(extreme(high, z, false)) != bits(max(x, y, z)) {
					t.Fatalf("extremes for %x %x %x disagree with native min and max", a, b, c)
				}
			}
		}
	}
}

func TestFloatExtremeBits(t *testing.T) {
	compareExtremes(t, []uint32{
		0, 1 << 31, 1, 0x3f800000, 0xbfc00000, 0x7f800000, 0xff800000,
		0x7f800001, 0x7fc00001, 0xff800003, 0xffc00007,
	}, math.Float32frombits, math.Float32bits, Float32Extreme)
	compareExtremes(t, []uint64{
		0, 1 << 63, 1, 0x3ff0000000000000, 0xbff8000000000000,
		0x7ff0000000000000, 0xfff0000000000000, 0x7ff0000000000001,
		0x7ff8000000000001, 0xfff0000000000003, 0xfff8000000000007,
	}, math.Float64frombits, math.Float64bits, Float64Extreme)
}
