package main

type Real float32

func check64(p, n, a, b, nan float64) {
	println(min(a, b, n, p), max(a, b, n, p))
	println(min(p, n), min(n, p), max(n, p), max(p, n))
	println(min(a, nan), max(a, nan), min(nan, b), max(nan, b))
	println(min(a, b, nan, p, n), max(p, n, a, nan, b))
	println(min(a, 0.5, -0.125), max(a, 0.5, b))
	println(min(0, n), max(n, 0), min(0, nan), max(0, nan))
	println(complex(a, 1), complex(2, b))
}

func check32(p, n, a, b, nan Real) {
	println(min(a, b, n, p), max(a, b, n, p))
	println(min(p, n), min(n, p), max(n, p), max(p, n))
	println(min(a, nan), max(a, nan), min(nan, b), max(nan, b))
	println(min(a, b, nan, p, n), max(p, n, a, nan, b))
	println(min(a, 0.5, -0.125), max(a, 0.5, b))
	println(min(0, n), max(n, 0), min(0, nan), max(0, nan))
	println(complex(a, 1), complex(2, b))
}

func main() {
	p := 0.0
	n := -p
	a, b := 2.0, -8.0
	nan := p / p
	check64(p, n, a, b, nan)
	check32(Real(p), Real(n), Real(a), Real(b), Real(nan))
	x, y := "a", "a\xff"
	println(min(x, y), max(x, y)[1], min(int(a), 4), max(int(b), -2))
}
