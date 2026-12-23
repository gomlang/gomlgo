package main

type Wide complex128

func loop(a, b Wide) (Wide, Wide) {
	for i := 0; i < 3; i++ {
		var temporary Wide
		println(temporary, a, b, a == b, a != b)
		temporary = (a + b) * (a - b)
		println(temporary, a/b, -b, +b)
		println(real(temporary), imag(temporary), complex64(temporary))
		a, b = b, Wide(complex(-imag(a), real(a)))
	}
	return a, b
}

func pointer(a Wide) {
	saved := func() Wide { return a }
	b := a
	reference := &b
	for i := 0; i < 3; i++ {
		a, b = b, a+1i
		println(saved(), *reference)
	}
}

func main() {
	zero := 0.0
	a, b := loop(1+2i, 3-4i)
	pointer(a)
	println(a, b)
	a, b = loop(Wide(complex(-zero, zero)), Wide(complex(1/zero, zero/zero)))
	println(a, b)
	a, b = loop(1e300+2e300i, 1e-300-2e-300i)
	println(a, b)
}
