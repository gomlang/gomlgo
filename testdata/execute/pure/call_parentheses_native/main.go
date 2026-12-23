package main

import (
	"maps"
	m "math"
	"slices"
	"strings"
)

func main() {
	(println)((m.Sqrt)(81) == 9, (strings.ToUpper)("go"))
	v := (slices.Grow[[]int, int])([]int{1}, 3)
	(println)(len(v), cap(v) >= 4)
	for item := range (slices.Values[[]int, int])([]int{2, 3}) {
		(println)(item)
	}
	copied := (maps.Clone[map[int]int, int, int])(map[int]int{5: 6})
	(println)(copied[5])
}
