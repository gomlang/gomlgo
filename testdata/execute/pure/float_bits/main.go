package main

import "math"

type sample float32

func main() {

	for _, b := range []uint32{0x7f800001, 0x7fc00001, 0x7fffffff, 0xff800001, 0xffc00001, 0xffffffff} {
		x := math.Float32frombits(b)
		z := complex(x, x)
		println(b, math.Float32bits(x), math.Float32bits(float32(sample(x))), math.Float64bits(float64(x)), math.Float32bits(float32(float64(x))), math.Float32bits(real(z)), math.Float32bits(imag(z)), math.Float32bits(x+x))
	}
	for _, b := range []uint64{0x7ff0000000000001, 0x7ff8000000000001, 0x7fffffffffffffff, 0xfff0000000000001, 0xfff8000000000001, 0xffffffffffffffff} {
		x := math.Float64frombits(b)
		println(b, math.Float64bits(x), math.Float32bits(float32(x)), math.Float64bits(x+x))
	}
	seed := uint64(462331)
	next := func() (float64, float32) {
		seed = seed*2862933555777941757 + 3037000493
		return math.Float64frombits(seed), math.Float32frombits(uint32(seed))
	}
	for range 64 {
		a, e := next()
		b, f := next()
		c, g := next()
		d, h := next()
		x := complex(a, b) / complex(c, d)
		y := complex(e, f) / complex(g, h)
		println(math.Float64bits(real(x)), math.Float64bits(imag(x)), math.Float32bits(real(y)), math.Float32bits(imag(y)))
	}
}
