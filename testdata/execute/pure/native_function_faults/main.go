package main

import "strings"

func report() {
	println(recover() != nil)
}

func nilFunction() {
	f := strings.ToUpper
	println(f == nil)
	f = nil
	println(f == nil)
	defer report()
	f("x")
}

func callback() {
	defer func() { println(recover().(string)) }()
	mapText := strings.Map
	mapText(func(r rune) rune { panic("callback") }, "x")
}

func deferred() {
	repeat := strings.Repeat
	defer report()
	defer repeat("x", -1)
}

func main() {
	nilFunction()
	callback()
	deferred()
	repeat := strings.Repeat
	defer func() { println(recover().(string)) }()
	repeat("x", -1)
}
