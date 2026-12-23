package main

import "slices"

func main() {
	data := make([]int, 65536)
	data[0] = 9
	data[len(data)-1] = -3
	total := 0
	for range 16 {
		copy := slices.Clone(data)
		copy[0]++
		total += copy[0] + copy[len(copy)-1]
	}
	println(total, data[0])
}
