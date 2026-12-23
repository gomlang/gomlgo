package main

func check(z, w complex128) {
	println(z/w, complex64(z)/complex64(w))
}

func display(x float32) {
	println(x, complex(x, x), float64(x), complex(float64(x), float64(x)))
}

func main() {
	zero := 0.0
	inf := 1 / zero
	nan := zero / zero
	check(1+2i, 3+4i)
	check(-1-2i, -3-4i)
	check(4, 1+3i)
	check(3+4i, 0)
	check(1i, 0)
	check(0, 0)
	check(1, 0)
	check(1, complex(-zero, zero))
	check(1e300+1e300i, 2e300+3e300i)
	check(1e-300+1e-300i, 1e-300+3e-300i)
	check(1i, 1e300+3e300i)
	check(complex(inf, 1), 1+1i)
	check(1+1i, complex(inf, 1))
	check(complex(nan, inf), 1+2i)
	check(1+2i, complex(nan, inf))
	display(float32(inf))
	display(float32(-inf))
	display(float32(nan))
	display(float32(-zero))
	display(1e-24)
	display(1e-5)
	display(1e6)
	display(0x1p-149)
	display(3.4e38)
}
