package main

func main() {
	counts := make(map[int]int, 256)
	for i := 0; i < 60000; i++ {
		counts[i&255]++
	}
	sum := 0
	for k, v := range counts {
		sum += k * v
	}
	println(len(counts), counts[0], sum)
}
