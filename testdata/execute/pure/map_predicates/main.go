package main

import "maps"

type key struct{ name string }
type entries map[key]int
type alias map[key]int
type rows map[key][]int

func equal[A, B ~map[K]V, K, V comparable](a A, b B) bool {
	return maps.Equal(a, b)
}

func main() {
	x, y := key{"x"}, key{"y"}
	data := entries{x: 1, y: 2}
	other := alias{x: 1, y: 2}
	same := maps.Equal[entries, alias]
	println("equal", equal(data, other), same(data, other))
	other[x]++
	println("different", same(data, other), same(data, alias{x: 1}), same(data, alias{x: 1, key{"z"}: 2}))
	var empty entries
	println("nil", maps.Equal(empty, alias{}), maps.EqualFunc(empty, rows{}, nil))
	maps.DeleteFunc(empty, nil)
	list := rows{x: {1}, y: {2}}
	count := 0
	matches := maps.EqualFunc(data, list, func(a int, b []int) bool {
		count++
		b[0]++
		return a == b[0]-1
	})
	println("predicate", matches, count, list[x][0], list[y][0])
	count = 0
	reject := func(a int, b []int) bool {
		count++
		return false
	}
	passed := maps.EqualFunc(data, list, reject)
	println("short", passed, count)
	count = 0
	passed = maps.EqualFunc(entries{x: 1}, rows{y: {1}}, reject)
	println("missing", passed, count)
	count = 0
	passed = maps.EqualFunc(data, rows{}, reject)
	println("size", passed, count)
	remove := maps.DeleteFunc[entries]
	remove(data, func(k key, v int) bool { return k == x && v == 1 })
	println("delete", len(data), data[y])
	updated := entries{x: 1, y: 2, key{"z"}: 3}
	count = 0
	maps.DeleteFunc(updated, func(k key, v int) bool {
		count++
		for other := range updated {
			if k != other {
				delete(updated, other)
			}
		}
		return false
	})
	println("mutated", len(updated), count)
	zero := 0.0
	nan := zero / zero
	floats := map[float64]int{}
	floats[nan] = 1
	maps.DeleteFunc(floats, func(k float64, v int) bool { return true })
	println("nan", maps.Equal(floats, floats), len(floats), maps.Equal(map[int]float64{1: nan}, map[int]float64{1: nan}))
}
