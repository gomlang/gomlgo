package main

type Wide complex128
type Real float32
type Count int8
type Narrow complex64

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

func mixed[T ~complex64 | ~complex128](a T, n Count) {
	x, y := n, n
	pointer := &y
	z := a
	read := func() T { return z }
	for i := 0; i < 4; i++ {
		x, y = y+1, x+2
		z, a = a+T(1i), z+T(2i)
		println(x, y, *pointer, z, a, read())
	}
}

func main() {
	mixed(Narrow(1.25+3.5i), Count(127))
	mixed(Wide(-1e70+1e-70i), Count(-128))
	blend(1+2i, 3-4i, 1.25, -2.5)
	escaped(1-2i, 1.5)
}
