package nativebridge

import (
	"math"
	"reflect"
	"testing"
)

func TestSmallFloatBitRoundTrips(t *testing.T) {
	type tiny float32
	for _, bits := range []uint32{0, 0x80000000, 1, 0x7f800000, 0x7f800001, 0x7fffffff, 0xff800001, 0xffc00010} {
		value := math.Float32frombits(bits)
		for _, v := range []any{NewFloatValue("float32", uint64(bits)), reflect.ValueOf(tiny(value))} {
			if got := ValueFloatBits(v); got != uint64(bits) {
				t.Fatalf("float32 got %#x, want %#x", got, bits)
			}
		}
		other := bits ^ 0x80000000
		z := NewComplexValue("complex64", uint64(bits), uint64(other))
		if got := ValueComplexRealBits(z); got != uint64(bits) {
			t.Fatalf("real got %#x, want %#x", got, bits)
		}
		if got := ValueComplexImaginaryBits(z); got != uint64(other) {
			t.Fatalf("imaginary got %#x, want %#x", got, other)
		}
	}
}
