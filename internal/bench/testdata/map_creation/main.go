package main

func main() {
	total := 0
	for i := 0; i < 50000; i++ {
		m := map[int]int{i: i + 1}
		total += m[i]
	}
	println(total)
}
