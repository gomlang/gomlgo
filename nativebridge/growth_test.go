package nativebridge

import (
	"math"
	"slices"
	"testing"
)

func TestSliceAllocationSize(t *testing.T) {
	for _, n := range []int{0, 1, 2, 3, 7, 8, 9, 11, 17, 32, 63, 64, 65, 71, 72, 127, 128, 129, 192, 200, 201, 255, 256, 257, 4095, 4096, 4097, 8192, 8193, 32759, 32760, 32761, 32767, 32768, 32769, 65537} {
		bytes := slices.Grow([]byte(nil), n)
		if got := SliceAllocationSize(n, false); got != cap(bytes) {
			t.Fatalf("size %d got %d want %d", n, got, cap(bytes))
		}
		pointers := slices.Grow([]*int(nil), n)
		if got := SliceAllocationSize(8*n, true); got != 8*cap(pointers) {
			t.Fatalf("pointer count %d got %d bytes want %d", n, got, 8*cap(pointers))
		}
	}
	for _, n := range []int{-1, math.MaxInt} {
		if got := SliceAllocationSize(n, true); got != -1 {
			t.Fatalf("invalid size %d rounded to %d", n, got)
		}
	}
}
