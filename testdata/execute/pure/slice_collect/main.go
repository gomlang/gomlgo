package main

import (
	"iter"
	"maps"
	"slices"
)

type item struct{ data []int }
type group []item

var initial = slices.Collect(slices.Chunk([]int{7, 8, 9}, 2))

func extend[S ~[]E, E any](input S, seq iter.Seq[E]) S {
	return slices.AppendSeq(input, seq)
}

func report(f func()) {
	defer func() {
		if v := recover(); v != nil {
			if err, ok := v.(error); ok {
				println("caught", err.Error())
			} else {
				println("caught", v.(string))
			}
		}
	}()
	f()
}

func main() {
	println("initial", len(initial), initial[0][1], initial[1][0])
	values := []int{1, 2, 3, 4}
	appended := slices.AppendSeq(values[:1], slices.Values(values[:3]))
	println("overlap", len(appended), appended[1], appended[2], appended[3], values[3])
	var empty []int
	seq := slices.Values(empty)
	a := slices.Collect(seq)
	b := slices.AppendSeq(empty, seq)
	c := extend(make([]int, 0, 3), seq)
	println("empty", a == nil, b == nil, c == nil, cap(c))
	items := group{{[]int{4}}, {[]int{5}}}
	collect := slices.Collect[item]
	copy := collect(slices.Values(items))
	copy[0].data[0] = 6
	copy[1].data = []int{7}
	println("copy", copy[0].data[0], items[0].data[0], copy[1].data[0], items[1].data[0])
	appendTo := slices.AppendSeq[group]
	result := appendTo(items, func(yield func(item) bool) { yield(item{[]int{8}}) })
	println("named", len(result), result[2].data[0])
	keys := slices.Collect(maps.Keys(map[int]int{1: 2, 3: 4}))
	println("keys", len(keys), keys[0]+keys[1])
	var late func(int) bool
	saved := slices.Collect(func(yield func(int) bool) {
		late = yield
		yield(8)
	})
	report(func() { late(9) })
	println("guard", len(saved), saved[0])
	report(func() {
		slices.AppendSeq(values[:0], func(yield func(int) bool) {
			yield(12)
			panic("iterator panic")
		})
	})
	println("partial", values[0])
}
