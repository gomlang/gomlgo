package main

var global float32 = 1.25

func twice(v float32) float32 {
	return v + v
}

func product(a, b complex64) complex64 {
	return a * b
}

func main() {
	a, z := global, complex64(1+3i)
	change := func(f float32, c complex64) {
		a += f
		z *= c
	}
	for i := 0; i < 4; i++ {
		global, a = a, twice(global)
		change(global, product(z, 1i))
		println(global, a, z)
	}
}
