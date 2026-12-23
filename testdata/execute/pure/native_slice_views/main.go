package main

import (
	"math"
	"slices"
)

func exercise[T int8 | int | uint16 | bool | float32 | string | complex64 | complex128](a, b, c T) {
	data := make([]T, 6, 9)
	data[0], data[1], data[2], data[3] = a, b, c, b
	ptr := &data[1]
	win := slices.Clip(data[1:4])
	refs := map[*T]int{ptr: 7}
	println(len(win), cap(win), &win[0] == ptr, refs[&win[0]])
	win[0] = a
	data[2] = b
	println(data[1] == a, win[1] == b)
	saved := slices.Clone(data)
	removed := slices.Delete(data[1:5], 1, 2)
	println(len(removed), cap(removed), &removed[0] == ptr, removed[1] == b)
	removed[0] = c
	println(*ptr == c, saved[1] == a)
	inserted := slices.Insert(removed, 1, a, b)
	println(len(inserted), cap(inserted), &inserted[0] == ptr, data[2] == a, data[3] == b)
}

func main() {
	var nilInts []int
	empty := make([]int, 0)
	println(slices.Clip(nilInts) == nil, slices.Clip(empty) == nil)
	exercise[int8](-128, -1, 127)
	exercise[int](1, 2, -1)
	exercise[uint16](65535, 0, 1)
	exercise[float32](1.2, 3, -4)
	exercise[bool](false, true, false)
	exercise[complex64](1+2i, -3+4i, 5-6i)
	exercise[complex128](1-2i, -3-4i, 5+6i)
	exercise[string]("a", "你好", "\x00\xff")
	s := make([]float64, 3, 5)
	s[0] = math.Float64frombits(0xfff0000000000123)
	s[1] = math.Float64frombits(0x8000000000000000)
	t := slices.Clip(s)
	println(&s[0] == &t[0], math.Float64bits(t[0]), math.Float64bits(t[1]))
	x := []complex128{complex(s[0], s[1]), 3 + 8i}
	y := slices.Clip(x[0:1])
	println(&x[0] == &y[0], math.Float64bits(real(y[0])), math.Float64bits(imag(y[0])))
	y[0] = 4 - 9i
	println(x[0] == 4-9i, x[1] == 3+8i)
}
