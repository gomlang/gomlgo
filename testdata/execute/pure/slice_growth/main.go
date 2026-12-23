package main

import "slices"

type word uint16

type record struct {
	name string
	n    int
}

type emptyPointers struct {
	hidden [0]*int
	x      int
}

var escaped any

func grow[T any](v T) {
	for _, n := range []int{1, 3, 17, 65, 255, 256, 257, 513, 1025} {
		x := make([]T, n)
		x[0] = v
		y := append(x, v)
		escaped = y
		z := slices.Grow(x[:1], n)
		println(n, len(y), cap(y), len(z), cap(z))
	}
	var empty []T
	x := append(empty, make([]T, 150)...)
	escaped = x
	println(cap(x), cap(slices.Grow(empty, 150)))
}

func bad[T any](x []T, n int) {
	defer func() {
		v := recover()
		if msg, ok := v.(string); ok {
			println("string", msg)
		} else if err, ok := v.(error); ok {
			println("error", err.Error())
		}
	}()
	y := slices.Grow(x, n)
	println(len(y), cap(y))
}

func main() {
	grow(byte(3))
	grow(word(11))
	grow(int64(5))
	grow([3]byte{1, 2, 3})
	grow(record{"value", 42})
	grow(emptyPointers{x: 29})
	grow(struct{}{})
	values := make([]int, 4, 5)
	values[3] = 100
	short := values[1:2]
	same := slices.Grow(short, 3)
	more := slices.Grow(short, 4)
	println(&short[0] == &same[0], &short[0] == &more[0], more[:4][2], cap(more))
	more[:4][2] = 77
	println(values[3])
	var nils []int
	println(slices.Grow(nils, 0) == nil, slices.Grow(nils, 1) == nil)
	const max = 1<<63 - 1
	bad(nils, -1)
	bad(nils, max)
	bad(short, max)
	bad([]struct{}{{}}, max-1)
	bad([]struct{}{{}}, max)
}
