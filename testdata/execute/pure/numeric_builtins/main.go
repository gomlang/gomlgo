package main

type Small int8
type Wide uint64

func integers[T ~int8 | ~int16 | ~uint32 | ~uint64](a, b T) {
	for i := 0; i < 3; i++ {
		println(a, +a, -a, ^a, min(a), max(a, b), min(b, a, 1), max(a, b, -a))
		a, b = -b, ^a
	}
}

func main() {
	integers(Small(-128), Small(127))
	integers(int16(-1), int16(1))
	integers(uint32(1<<31), uint32(1<<31-1))
	integers(Wide(1<<64-1), Wide(1<<63))
	x, y := float32(0), float32(1)
	z := complex(-x, y)
	for i := 0; i < 4; i++ {
		z = complex(-imag(z), +real(z))
		println(z, -z, +z, real(z), imag(z), min(x, -x), max(x, -x))
		x, y = min(x, -y, y), max(x, y, -x)
		println(x, y)
	}
}
