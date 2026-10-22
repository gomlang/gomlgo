package main

import "os"

var seed = 21
var second = record("B")

func init() { trace += "b" }
func main() {
	println(trace, answer, selected)
	for _, arg := range os.Args[1:] {
		println(arg)
	}
}
