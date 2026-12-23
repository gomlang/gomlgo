package main

import "maps"

type table map[int]int

func create(n int) table {
	m := table{1: n, 2: n + 1}
	defer func(a table) { a[3] = n + 2 }(m)
	return m
}

func retain(m table) func() table {
	return func() table { return m }
}

func main() {
	original := create(4)
	read := retain(original)
	duplicate := maps.Clone(original)
	sum := 0
	for _, value := range original {
		original = create(11)
		sum += value
	}
	for i := 0; i < 250; i++ {
		tmp := table{0: i}
		original[0] = tmp[0]
	}
	read()[1] = 31
	delete(read(), 2)
	println(sum, original[0], original[1], read()[1], len(read()), duplicate[1], duplicate[2])
	nested := []struct{ data table }{{read()}, {duplicate}}
	clear(read())
	println(len(nested[0].data), len(nested[1].data))
	cycle := map[int]any{1: duplicate}
	cycle[2] = cycle
	copy := maps.Clone(cycle)
	cycle = nil
	copy[2].(map[int]any)[1].(table)[2] = 39
	delete(copy, 1)
	println(duplicate[2], len(copy), len(copy[2].(map[int]any)))
	var empty table
	println(empty == nil, maps.Clone(empty) == nil, table{} == nil)
}
