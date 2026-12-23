package main

type Wide complex128
type Real float32

func blend(a, b Wide, x, y Real) {
	n := int64(1)
	ok := true
	for i := 0; i < 4; i++ {
		n += int64(x)
		x += y
		a += b
		b = a * Wide(complex(float64(x), float64(y)))
		ok = !ok
		println(n, a, b, x, y, ok)
		a, b, x, y = b, a, y, x
	}
}

func escaped(a Wide, x Real) {
	target := &a
	read := func() Real { return x }
	for i := 0; i < 3; i++ {
		a += complex(3, 4)
		x -= 0.125
		println(*target, a, x, read())
	}
}

func main() {
	blend(1+2i, 3-4i, 1.25, -2.5)
	escaped(1-2i, 1.5)
}
