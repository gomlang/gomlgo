package main

import "math"

func main() {
	x, y, z := float32(1+1.0/(1<<13)), float32(1-1.0/(1<<13)), float32(-1)
	a, b, c := 1+1.0/(1<<27), 1-1.0/(1<<27), -1.0
	d := math.Float64frombits(1 << 63)
	e := math.Float32frombits(1)
	f := math.Float64frombits(0x7ff0000000000013)
	g := math.Float32frombits(0x7f800001)
	for i := 0; i < 1; i++ {
		z += x * y
		c += a * b
		d *= a
		e *= 0.5
		f += b
		g *= y
	}
	println(math.Float32bits(z), math.Float64bits(c))
	println(math.Float64bits(d), math.Float32bits(e))
	println(math.Float64bits(f), math.Float32bits(g))
}
