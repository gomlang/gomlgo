package nativebridge

import "testing"

func TestPrimitiveStorage(t *testing.T) {
	for _, n := range []int{0, 1, 65536} {
		b, flags := MakeByteStorage(n), MakeBoolStorage(n)
		if b == nil || flags == nil || len(b) != n || len(flags) != n {
			t.Fatalf("storage length %d", n)
		}
		for i := range n {
			if flags[i] || b[i] != 0 {
				t.Fatalf("non-zero storage at %d", i)
			}
		}
	}
	for _, n := range []int{-1, int(^uint(0) >> 1)} {
		if MakeByteStorage(n) != nil || MakeBoolStorage(n) != nil {
			t.Fatalf("allocated invalid length %d", n)
		}
	}
}
