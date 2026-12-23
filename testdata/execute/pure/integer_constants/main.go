package main

type Small int8

const one = 1 + 0i

func arithmetic[T ~int8 | ~uint8](value T) {
	println(value+1.0, 1.0+value, value*2.0, 2.0*value, value/2.0, 2.0/value)
	println(value+one, one-value, value%2.0, 2.0&value, value|one)
	value += 2.0
	println(value)
}

func exact[T ~int64 | ~uint64](value T) {
	const wide = 9007199254740993.0
	var copy T = wide + 0i
	println(value+wide, copy-value, copy == wide)
}

func main() {
	arithmetic(Small(-127))
	arithmetic(uint8(255))
	exact(int64(-1))
	exact(uint64(3))
	for _, shift := range []uint{0, 1, 7, 8, 31, 32, 63, 64, 65, 1<<64 - 1} {
		println(int8(1.0<<shift), int32(1.0<<shift), uint64(1.0<<shift))
	}
}
