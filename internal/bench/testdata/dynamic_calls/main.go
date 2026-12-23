package main

func sum(x, y int) int { return x + y }
func main() {
	add := sum
	n := 0
	for i := 0; i < 50000; i++ {
		n = add(n, i)
	}
	println(n)
}
