package nativebridge

import (
	"math"
	"reflect"
	"runtime"
	"testing"
)

func TestComplexSliceStorageSharesComponents(t *testing.T) {
	a := []int32{12, 34, int32(math.Float32bits(1)), int32(math.Float32bits(-2)), 0, 0, 0, 0}
	result := NewComplexStorageSlice(a[2:6], 1, "[]complex64")
	values := result.(reflect.Value).Interface().([]complex64)
	if cap(values) != 2 || len(values) != 1 || values[0] != 1-2i || !SharedSlice(result, StorageAddress(a, 2), 2) {
		t.Fatalf("wrong complex64 shape %v", values)
	}
	values = append(values, -3+4i)
	if a[4] != int32(math.Float32bits(-3)) || a[5] != int32(math.Float32bits(4)) {
		t.Fatal("append lost imaginary component")
	}
	words := Complex64SliceStorage(reflect.ValueOf(values[:0]))
	if len(words) != 4 || &words[2] != &a[4] {
		t.Fatal("complex64 view lost capacity")
	}
	type number complex128
	b := []number{1 - 2i, 3 + 4i, 5 + 6i}
	components := Complex128SliceStorage(reflect.ValueOf(b[1:2]))
	if len(components) != 4 || components[2] != math.Float64bits(5) || components[3] != math.Float64bits(6) {
		t.Fatal("lost values outside the visible length")
	}
	components[0] = uint64(1) << 63
	components[1] = 0x7ff8000000000001
	view := NewComplexStorageSlice(components, 1, "[]complex128").(reflect.Value).Interface().([]complex128)
	runtime.GC()
	if &view[0] != (*complex128)(&b[1]) || !math.Signbit(real(view[0])) || math.Float64bits(imag(view[0])) != components[1] {
		t.Fatal("complex128 bits or alias changed")
	}
}

func TestComplexSliceStorageRejectsInvalidLayouts(t *testing.T) {
	if ValidValue(NewComplexStorageSlice(make([]int32, 3), 1, "[]complex64")) ||
		ValidValue(NewComplexStorageSlice(make([]int32, 2), 2, "[]complex64")) ||
		ValidValue(NewComplexStorageSlice(make([]int32, 4), -1, "[]complex64")) ||
		ValidValue(NewComplexStorageSlice(make([]int32, 4), 1, "[]complex128")) ||
		ValidValue(NewComplexStorageSlice(make([]uint64, 2), 1, "[]complex64")) ||
		ValidValue(NewComplexStorageSlice(make([]uint64, 2), 1, "[]string")) ||
		ValidValue(NewComplexStorageSlice(make([]uint64, 2), 1, "[]uint64")) {
		t.Fatal("accepted invalid layout")
	}
	if Complex128SliceStorage(reflect.ValueOf([]complex64{1})) != nil ||
		Complex64SliceStorage(reflect.ValueOf([]uint64{1})) != nil ||
		Complex64SliceStorage(reflect.ValueOf([]*int{nil})) != nil ||
		Complex64SliceStorage(reflect.ValueOf([]complex64(nil))) != nil ||
		Complex128SliceStorage(nil) != nil {
		t.Fatal("accepted an incompatible input")
	}
	if NilValue(NewComplexStorageSlice([]int32{}, 0, "[]complex64")) || Complex128SliceStorage(reflect.ValueOf([]complex128{})) == nil {
		t.Fatal("empty slice became nil")
	}
}
