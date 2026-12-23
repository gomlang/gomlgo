package main

func main() {
	var nilMap map[[4096]int][4097]int
	empty := make(map[[4096]int][4097]int)
	count := 0
	for range nilMap {
		count++
	}
	for range empty {
		count++
	}
	var ints map[int]int
	k, v := 1, 2
	for k, v = range ints {
		count++
	}
	println(count, k, v)
}
