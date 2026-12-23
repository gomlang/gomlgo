package main

import (
	"fmt"
	m "math"
	"slices"
	"strconv"
	"strings"
)

var root = m.Sqrt

func apply(f func(float64) float64, n float64) float64 {
	return f(n)
}

func choose() func(string) string {
	return strings.ToUpper
}

func main() {
	println(root != nil, root(9) == 3, apply(m.Sqrt, 16) == 4)
	var anyFunc any = root
	f, ok := anyFunc.(func(float64) float64)
	println(ok, f(36) == 6)
	parse := strconv.Atoi
	n, err := parse("17")
	println(n, err == nil)
	_, err = parse("x")
	println(err != nil)
	format := fmt.Sprintf
	args := []any{7, "go"}
	println(format("%d/%s", args...), format("n=%d", n), format("plain"))
	upper := choose()
	mapText := strings.Map
	println(mapText(func(r rune) rune { return rune(upper(string(r))[0]) }, "abc"))
	grow := slices.Grow[[]int, int]
	values := grow([]int{2}, 3)
	println(len(values), cap(values) >= 4)
	done := make(chan bool)
	go func() { done <- root(81) == 9 }()
	println(<-done)
}
