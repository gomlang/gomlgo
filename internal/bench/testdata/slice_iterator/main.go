package main

import "slices"

func main() {
	values := make([]int, 10000)
	for i := range values {
		values[i] = i
	}
	sum := 0
	for value := range slices.Values(values) {
		sum += value
	}
	println(sum)
}
