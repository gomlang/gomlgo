package main

func main() {
	a := make([]int, 16384)
	a[0] = 123
	a[12500] = 77
	b := append([]int{}, a...)
	copy(b[1:], b)
	clear(b[:12000])
	println(b[0], b[1], b[12500], b[12501], len(b))
}
