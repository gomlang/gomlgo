package main

func main() {
	x := "a\x00b\xff"
	for i := 0; i < 12; i++ {
		x += x
	}
	y := x + "b"
	z := x + "a"
	count := 0
	for i := 0; i < 4000; i++ {
		if x == y[:len(x)] && z < y && y != z && z > x {
			count++
		}
	}
	println(count)
}
