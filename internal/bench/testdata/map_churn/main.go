package main

func main() {
	m := map[int]int{}
	for i := 0; i < 2000; i++ {
		m[i] = i
	}
	total := 0
	for i := 0; i < 12000; i++ {
		k := i % 100
		delete(m, k)
		total += len(m)
		m[k] = i
	}
	println(total, len(m), m[42])
}
