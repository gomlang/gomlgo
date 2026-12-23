package main

type Small int8
type Real float32

func values[T ~int8](x, y T) {
	var total T
	for i := int16(-2); i <= 2; i++ {
		total += (x*y + T(i)) / y
		x %= y
		x |= total
		total ^= x << uint16(i+2)
		x &= total >> 1
		total &^= T(i)
	}
	println(x, total)
}

func weighted(n int) float64 {
	var total float64
	for i := 0; i < n; i++ {
		total += float64(i%7) * 0.125
		n--
	}
	return total
}

func main() {
	println(weighted(9), weighted(-1))
	values(Small(-128), Small(-1))
	values(Small(-101), Small(123))
	var total float64
	x, y := Real(0.5), Real(0.25)
	for i := 5; i >= 0; i-- {
		n := Real(i % 3)
		x += y * n
		y = (y - x) / 2
		total += float64(x) * float64(y)
	}
	println(x, y, total)
	a, b := int8(2), int8(-1)
	for i := int8(127); i != -125; i++ {
		a, b = a+b, b-a
		b += i
	}
	println(a, b)
	for i := uint8(255); i != 2; i++ {
		a, b = b, a
		a += int8(i)
	}
	println(a, b)
}
