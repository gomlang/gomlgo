package main

import (
	"os"
	text "strings"
)

var trace string
var answer = twice(seed)
var first = record("A")

func init() { trace += "a" }

func main() {
	println(trace, answer, Box[int]{answer}.Get(), text.ToUpper("ok"), label())
	for _, arg := range os.Args[1:] {
		println(arg)
	}
}

func record(value string) int { trace += value; return len(trace) }
