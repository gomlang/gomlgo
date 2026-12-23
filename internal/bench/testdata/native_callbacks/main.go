package main

import "strings"

func main() {
	total := 0
	for i := 0; i < 300; i++ {
		text := strings.Map(func(value rune) rune {
			total += i
			return value + 1
		}, "abc")
		if text != "bcd" {
			panic("wrong result")
		}
	}
	println(total)
}
