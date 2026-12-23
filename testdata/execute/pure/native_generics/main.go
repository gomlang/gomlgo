package main

import "slices"

func duplicate[T any](s []T) []T {
	clone := slices.Clone[[]T, T]
	return clone(s)
}

func main() {
	ints := slices.Clone([]int{1, 2, 3})
	words := slices.Clone([]string{"go", "ml"})
	again := slices.Clone([]int{4, 5})
	explicit := slices.Clone[[]int]([]int{6})
	grouped := (slices.Clone[[]int, int])([]int{7})
	println(len(ints), ints[0], ints[2])
	println(len(words), words[0], words[1])
	println(len(again), again[0], again[1])
	println(len(explicit), explicit[0])
	println(len(grouped), grouped[0])
	cloneInts := slices.Clone[[]int, int]
	var cloneWords func([]string) []string = slices.Clone
	cloned := cloneInts(ints)
	cloned[0] = 8
	println(ints[0], cloned[0], cloneWords(words)[0], duplicate(ints)[2])
}
