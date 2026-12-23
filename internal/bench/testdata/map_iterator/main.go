package main

import "maps"

func main() {
	data := make(map[int]int, 10000)
	for i := 0; i < 10000; i++ {
		data[i] = i + 1
	}
	sum := 0
	for key, value := range maps.All(data) {
		sum += key + value
	}
	println(sum)
}
