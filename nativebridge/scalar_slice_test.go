package nativebridge

import (
	"math"
	"reflect"
	"runtime"
	"testing"
)

func checkStorage[T storageWord, U comparable](t *testing.T, key string, example U, bits T) {
	t.Helper()
	data := make([]T, 8)
	first := NewStorageSlice(data[1:6], 3, key)
	ref, ok := reflectedValue(first)
	if !ok {
		t.Fatalf("invalid slice for %s", key)
	}
	values := ref.Interface().([]U)
	if len(values) != 3 || cap(values) != 5 || !SharedSlice(first, StorageAddress(data, 1), 5) {
		t.Fatalf("unexpected slice shape for %s", key)
	}
	values[2] = example
	if data[3] != bits {
		t.Fatalf("writes through %s changed the wrong bits", key)
	}
	view := sliceStorage[T](reflect.ValueOf(values[1:1:4]))
	if len(view) != 3 || cap(view) != 3 || &view[0] != &data[2] || view[1] != bits {
		t.Fatalf("truncated or copied result storage for %s", key)
	}
	view[2] = bits
	if values[:5][3] != example {
		t.Fatalf("mutations outside len lost for %s", key)
	}
	if SharedSlice(first, StorageAddress(data, 2), 5) || SharedSlice(first, StorageAddress(data, 1), 4) {
		t.Fatalf("unrelated window matched for %s", key)
	}
	runtime.GC()
	if view[1] != bits || values[2] != example {
		t.Fatalf("missing storage after collection for %s", key)
	}
}

func TestScalarSliceStorageSharesCapacity(t *testing.T) {
	checkStorage(t, "[]bool", true, true)
	checkStorage(t, "[]string", "🙂\x00\xff", "🙂\x00\xff")
	checkStorage(t, "[]int8", int8(-1), byte(255))
	checkStorage(t, "[]uint16", uint16(0x8000), uint16(0x8000))
	checkStorage(t, "[]int16", int16(-2), uint16(0xfffe))
	checkStorage(t, "[]int32", int32(-123), int32(-123))
	checkStorage(t, "[]uint32", uint32(0x80000000), int32(-1<<31))
	checkStorage(t, "[]int64", int64(-1), ^uint64(0))
	checkStorage(t, "[]uint64", uint64(5), uint64(5))
	checkStorage(t, "[]int", -2, ^uint64(1))
	checkStorage(t, "[]uint", uint(3), uint64(3))
	checkStorage(t, "[]uintptr", uintptr(5), uint64(5))
	checkStorage(t, "[]float32", float32(-1), int32(-1082130432))
	checkStorage(t, "[]float64", float64(-2), uint64(0xc000000000000000))
}

func TestScalarSliceStorageKeepsFloatingPointBits(t *testing.T) {
	data := []int32{0x7f800001, -1 << 31}
	values := NewStorageSlice(data, 2, "[]float32").(reflect.Value).Interface().([]float32)
	if math.Float32bits(values[0]) != 0x7f800001 || math.Float32bits(values[1]) != 0x80000000 {
		t.Fatal("floating point bits changed")
	}
	if got := Int32SliceStorage(reflect.ValueOf(values)); &got[1] != &data[1] {
		t.Fatal("float32 data was copied")
	}
	type duration int64
	host := []duration{-2, 7}
	a := Uint64SliceStorage(reflect.ValueOf(host))
	a[1] = 21
	if host[1] != 21 || a[0] != ^uint64(1) {
		t.Fatal("named numeric storage diverged")
	}
}

func TestScalarSliceStorageRejectsInvalidViews(t *testing.T) {
	data := []uint64{11, 12}
	for _, key := range []string{"[]float32", "[]int8", "[]bool", "[]string", "[]interface", "[]complex64", "[]*int", "[][]byte", "string"} {
		if ValidValue(NewStorageSlice(data, 1, key)) {
			t.Fatalf("accepted uint64 backing for %s", key)
		}
	}
	if ValidValue(NewStorageSlice(data, -1, "[]int")) || ValidValue(NewStorageSlice(data, 3, "[]int")) ||
		ValidValue(NewStorageSlice([]byte{1}, 1, "[]bool")) || ValidValue(NewStorageSlice([]bool{true}, 1, "[]int8")) {
		t.Fatal("accepted invalid length or element type")
	}
	for _, value := range []any{nil, "invalid", reflect.ValueOf([]*int{new(int)}), reflect.ValueOf([]complex64{1}), reflect.ValueOf([]string{"a"})} {
		if Uint64SliceStorage(value) != nil || SharedSlice(value, 1, 1) {
			t.Fatal("accepted incompatible element storage")
		}
	}
	if NilValue(NewStorageSlice([]int32(nil), 0, "[]int32")) || Int32SliceStorage(reflect.ValueOf([]int32(nil))) != nil {
		t.Fatal("nil and empty slices were confused")
	}
	if StorageAddress(data, -1) != 0 || StorageAddress(data, len(data)) != 0 || BoolSliceStorage(reflect.ValueOf([]byte{1})) != nil {
		t.Fatal("invalid address or boolean slice")
	}
}

func TestStringSliceStoragePreservesPointerFields(t *testing.T) {
	type text string
	host := []text{"first", "", "last"}
	view := StringSliceStorage(reflect.ValueOf(host[1:2]))
	if len(view) != 2 {
		t.Fatal("missing string storage")
	}
	view[0] = string([]byte{1, 2, 3, 4})
	view[1] = "updated"
	runtime.GC()
	if host[1] != "\x01\x02\x03\x04" || host[2] != "updated" {
		t.Fatal("changes to the named string slice did not survive collection")
	}
	for _, key := range []string{"[]uint64", "[]complex128", "[]interface", "[][]byte", "[]*string"} {
		if ValidValue(NewStorageSlice(view, 1, key)) {
			t.Fatalf("reinterpreted string storage as %s", key)
		}
	}
	if StringSliceStorage(reflect.ValueOf([]complex128{1})) != nil || StringSliceStorage(reflect.ValueOf([]any{"a"})) != nil {
		t.Fatal("accepted incompatible pointer layout")
	}
}
