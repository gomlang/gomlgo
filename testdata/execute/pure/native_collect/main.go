package main

import (
	"iter"
	"slices"
)

func items(y func(int) bool) {
	if y(1) {
		y(2)
	}
}

func main() {
	var seq iter.Seq[int] = items
	got := slices.Collect(seq)
	println(len(got), got[0])
}
