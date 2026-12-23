package main

type Single float32
type Pair complex64

func floats[T ~float32 | ~float64](a, b T) {
	for i := 0; i < 3; i++ {
		value := a / b
		println(a+b, a-b, a*b, value, min(a, b), max(a, b))
		println(a == b, a != b, a < b, a <= b, a > b, a >= b)
		println(float32(value), float64(value), int8(value), uint32(value), int64(value), uint64(value))
		a, b = -b, value
	}
}

func pairs[T ~complex64 | ~complex128](a, b T) {
	for i := 0; i < 3; i++ {
		value := a / b
		println(a+b, a-b, a*b, value, a == b, a != b)
		println(complex64(value), complex128(value))
		a, b = -b, value
	}
}

func widen(x Single) Single {
	for i := 0; i < 3; i++ {
		x += Single(i)
	}
	return x
}

func captured(x Single, y Pair) {
	read := func() (Single, Pair) { return x, y }
	for i := 0; i < 3; i++ {
		x += Single(i)
		y *= 1 + 2i
		a, b := read()
		println(x, y, a, b)
	}
}

func main() {
	captured(-0.5, 2-1i)
	zero := 0.0
	floats(Single(0x1p-149), Single(-1))
	floats(1e308, -1e-300)
	floats(float32(-zero), float32(zero))
	floats(1.0, -zero)
	pairs(Pair(1+2i), Pair(3+4i))
	pairs(complex64(1-1i), complex64(complex(-zero, zero)))
	pairs(complex(1e300, 1e300), complex(2e300, 3e300))
	start := uint64(1<<63 + 1<<39)
	for i := start - 1; i <= start+1; i++ {
		println(float32(i), float32(float64(i)), widen(Single(i)))
	}
}
