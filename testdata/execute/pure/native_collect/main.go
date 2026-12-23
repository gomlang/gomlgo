package main

import (
	"iter"
	"slices"
)

func items(y func(int) bool) {
	if y(2) {
		y(1)
	}
}

func main() {
	var seq iter.Seq[int] = items
	got := slices.Collect(seq)
	sorted := slices.Sorted(seq)
	println(len(got), got[0], sorted[0])
	next, stop := iter.Pull(seq)
	defer stop()
	v, ok := next()
	println(v, ok)
	stop()
	v, ok = next()
	println(v, ok)
	nextPair, stopPair := iter.Pull2(slices.All(got))
	defer stopPair()
	for {
		k, v, ok := nextPair()
		println(k, v, ok)
		if !ok {
			break
		}
	}
}
