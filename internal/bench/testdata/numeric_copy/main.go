package main

func main() {
	a := make([]int, 65536)
	a[0] = 123
	b := append([]int{}, a...)
	for i := 0; i < 20; i++ {
		copy(b[1:], b)
		clear(b[40000:])
	}
	println(b[0], b[1], len(b))
}
