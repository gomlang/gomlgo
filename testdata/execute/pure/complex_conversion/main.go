package main

type Small complex64
type Wide complex128

func round[T ~complex128 | ~complex64](start T) {
	for i := 0; i < 4; i++ {
		small := Small(start)
		wide := Wide(start)
		conversion := complex128(small)
		println(start, small, wide, conversion, T(small) == start, complex64(wide))
		start = T(wide + 0.125 + 0.0625i)
	}
}

func main() {
	zero := 0.0
	round(Small(complex(float32(-zero), float32(zero))))
	round(Wide(complex(-zero, zero)))
	round(Wide(complex(1/zero, zero/zero)))
	round(Wide(complex(-1e200, 1e-200)))
	round(Small(1e-40 + 1e-45i))
	round(Wide(1.0000000596046448 + 1.000000059604645i))
}
