package main

func main() {
	a := make(map[int]int)
	for i := 0; i < 20000; i++ {
		a[i] = i
	}
	sum := 0
	for i := 0; i < 20000; i++ {
		sum += a[i]
	}
	println(sum)
}
