package main

import "strings"

func worker(index int, results chan int) {
	total := 0
	outer := strings.Map(func(upper rune) rune {
		inner := strings.Map(func(lower rune) rune {
			total += index + int(upper) + int(lower)
			return lower - 32
		}, "xy")
		if inner != "XY" {
			panic("inner callback")
		}
		return upper + 32
	}, "AB")
	if outer != "ab" {
		panic("outer callback")
	}
	results <- total
}

func main() {
	results := make(chan int)
	for index := 0; index < 80; index++ {
		go worker(index, results)
	}
	total := 0
	for count := 0; count < 80; count++ {
		total += <-results
	}
	println(total)
}
