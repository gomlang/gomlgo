package main

type item struct{ n int }
type ref *item

func pair[P ref](n int) []P {
	return []P{{n: n}, {n: n}}
}

var next int

func tick() int {
	next++
	return next
}

func main() {
	a := []*item{{tick()}, {n: tick()}, {}, {}}
	a[2].n = 42
	println(a[0].n, a[1].n, a[2].n, a[3].n, a[2] == a[3])
	b := pair[ref](7)
	b[0].n++
	println(b[0].n, b[1].n, b[0] == b[1])
	m := map[*item]*item{{tick()}: {tick()}}
	for k, v := range m {
		println(k.n, v.n, k == v)
	}
	arrays := []*[4]int{{2: tick()}, {1, 2}}
	slices := []*[]int{{tick(), tick()}, {}}
	maps := []*map[int]*item{{1: {tick()}}, {}}
	println(arrays[0][2], arrays[1][1], (*slices[0])[1], *slices[1] == nil)
	println((*maps[0])[1].n, *maps[1] == nil, next)
}
