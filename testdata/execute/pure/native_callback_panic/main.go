package main

import "strings"

func mapped() {
	defer func() { println("recovered", recover() != nil) }()
	strings.Map(func(r rune) rune {
		defer strings.ToUpper("deferred")
		panic("callback")
	}, "x")
}

func main() {
	defer strings.ToUpper("done")
	mapped()
	println(strings.Repeat("x", 3))
}
