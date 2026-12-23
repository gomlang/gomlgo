package main

import (
	"iter"
	"slices"
)

type item struct{ count int }
type group []item

func chunks[S ~[]E, E any](data S, width int) iter.Seq[S] {
	return slices.Chunk(data, width)
}

func invalid(width int) {
	defer func() {
		println("invalid", recover().(string))
	}()
	_ = slices.Chunk([]int{}, width)
	panic("returned")
}

func main() {
	data := []int{1, 2, 3, 4, 5}
	seq := slices.Chunk(data, 2)
	data[0] = 10
	for part := range seq {
		println("chunk", len(part), cap(part), part[0])
		part[0]++
		extended := append(part, 100)
		println("append", extended[len(part)])
	}
	println("source", data[0], data[2], data[4])
	for part := range seq {
		println("stop", part[0])
		break
	}
	seq(func(part []int) bool {
		println("callback", part[0])
		return false
	})
	n := int(^uint(0) >> 1)
	for part := range slices.Chunk(data, n) {
		println("large", len(part), cap(part))
	}
	var empty group
	for range chunks(empty, 1) {
		panic("nil chunk")
	}
	source := group{{1}, {2}, {3}, {4}}
	factory := slices.Chunk[group]
	for part := range factory(source, 2) {
		println("named", len(part), cap(part), part[0].count)
		source[2].count = 7
	}
	for part := range chunks(source, 1) {
		println("generic", part[0].count)
	}
	invalid(0)
	invalid(-1)
}
