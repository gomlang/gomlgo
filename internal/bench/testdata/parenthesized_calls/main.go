package main

func sum(x, y int) int     { return x + y }
func add[T ~int](x, y T) T { return x + y }

func main() {
	n := 0
	for i := 0; i < 25000; i++ {
		n = (sum)(n, i)
		n = (add[int])(n, i)
	}
	println(n)
}
