package main

import "math"

type Small int8
type Offset uint16
type Code int32
type Amount uint64
type Ratio float32

func exercise[T ~int | ~int8 | ~int16 | ~uint16 | ~int32 | ~uint32 | ~int64 | ~uint64 | ~uintptr](x, y T) {
	nums := make([]T, 5, 9)
	nums[0], nums[1], nums[2] = x, y, x
	snapshot := [3]T(nums)
	ptr := &nums[1]
	view := (*[3]T)(nums[1:])
	println(view[0], ptr == &view[0], snapshot[0])
	println(copy(nums[1:], nums), nums[1], nums[2], nums[3])
	println(copy(nums, nums[1:4]), nums[0], nums[1], nums[2])
	nums = append(nums, nums[1:4]...)
	*view = [3]T{x, y, y}
	println(*ptr, snapshot[1], nums[2], nums[5], nums[6])
	clear(nums[1:7])
	println(*ptr, nums[0], nums[6], nums[7])
	nums = append(nums, nums...)
	*ptr = y
	println(nums[1], nums[8], *ptr)
	var arr [2]T
	println(copy(arr[:], nums), arr[0], arr[1])
	arr[0], arr[1] = y, x
	println(copy(nums, arr[:]), nums[0], nums[1])
}

func main() {
	exercise[int](-1, 5)
	exercise[Small](-128, 127)
	exercise[int16](-32768, 32767)
	exercise[Offset](65535, 0x8000)
	exercise[Code](-2147483648, 0x7fffffff)
	exercise[uint32](0xffffffff, 0x80000000)
	exercise[int64](-1<<63, 1<<63-1)
	exercise[Amount](1<<64-1, 1<<63)
	exercise[uintptr](1<<63, 1<<64-1)
	s := []Ratio{Ratio(math.Float32frombits(0xff800123)), -1.5, 100}
	s = append(s, s...)
	copy(s[1:3], s)
	clear(s[2:4])
	for _, x := range s {
		println(math.Float32bits(float32(x)))
	}
	d := make([]float64, 4)
	d[1] = math.Float64frombits(0x8000000000000000)
	d[2] = math.Float64frombits(0x7ff0000000001234)
	(*[2]float64)(d)[0] = d[2]
	d = append(d, d...)
	clear(d[1:3])
	for _, x := range d {
		println(math.Float64bits(x))
	}
	runes := []Code("A\xff\xed\xa0\x80界🌍")
	t := string(runes[1:])
	runes[1] = -1
	runes[2] = 0xd800
	runes[3] = 0x110000
	println(t, string(runes), string([]int32(nil)))
}
