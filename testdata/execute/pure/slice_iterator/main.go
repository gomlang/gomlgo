package main

import (
	"iter"
	"slices"
)

type row struct {
	name  string
	count int
}

type rows []row

var initial = slices.Backward([]string{"a", "b"})

func sequence[S ~[]E, E any](data S) iter.Seq[E] {
	return slices.Values(data)
}

func main() {
	for i, s := range initial {
		println("init", i, s)
	}
	data := []int{1, 2, 3}
	seq := slices.Values(data)
	data[0] = 4
	for x := range seq {
		println("values", x)
		data[1] = 5
	}
	seq(func(x int) bool {
		println("stop", x)
		return false
	})
	for i, x := range slices.All(data) {
		println("all", i, x)
		data[2] = 6
	}
	for i, x := range slices.Backward(data) {
		println("backward", i, x)
		data[1] = 7
		if i == 1 {
			break
		}
	}
	source := rows{{"red", 1}, {"blue", 2}}
	all := slices.All[rows]
	for i, v := range all(source) {
		println(i, v.name, v.count)
		source[1].count = 9
	}
	for v := range sequence(source) {
		println(v.name, v.count)
	}
	var empty []int
	for range slices.Backward(empty) {
		panic("empty iteration")
	}
}
