package main

type small int8

func arithmetic[T ~int8](x, y T) T {
	z := x*y + 7
	return (z - y) ^ (x &^ 2)
}
func masked(x, y uint64) uint64 { return x&y | ((x ^ y) &^ 3) }
func sequence(y func(int, int) bool) {
	for i := 0; i < 3; i++ {
		if !y(i, i*2+1) {
			return
		}
	}
}
func unsafeYield() {
	var later func(int) bool
	f := func(y func(int) bool) { later = y; y(17) }
	n := 5
	for i := range f {
		n += i
	}
	defer func() { println("expired", recover().(error).Error(), n) }()
	later(19)
}
func fallback() {
	n := 8
	f := func(i int) int { n *= 2; return n / i }
	defer func() { println("panic", recover().(error).Error(), n) }()
	println(f(0))
}
func main() {
	println(arithmetic[small](99, 30), arithmetic[int8](-90, -122))
	println(masked(1<<63, 137))
	a, b := 10, 20
	ptr := &a
	stage := func(k, v int) int {
		old := a
		a, b = b+k, a-v
		return old + a*b
	}
	for i := 0; i < 4; i++ {
		println(stage(i, 2*i), a, b, *ptr)
		*ptr += 3
	}
	inc := func(v int) { a += v }
	inc(-2)
	alias := stage
	println(alias(-2, 4), a, b, *ptr)
	for k, v := range sequence {
		a += k + v
		b *= k + 1
	}
	println(a, b, *ptr)
	unsafeYield()
	fallback()
}
