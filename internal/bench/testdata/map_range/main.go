package main

func main() {
	m := map[int]int{}
	for i := 0; i < 10000; i++ {
		m[i] = 1
	}
	total := 0
	for i := 0; i < 500; i++ {
		for _, value := range m {
			total += value
			break
		}
	}
	for i := 0; i < 9999; i++ {
		delete(m, i)
	}
	for i := 0; i < 2000; i++ {
		for key := range m {
			total += key
		}
	}
	println(total)
}
