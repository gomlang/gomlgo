package main

func main() {
	z := complex64(1 + 2i)
	step := complex128(1 + 1i/256)
	var total complex128
	for i := 0; i < 24000; i++ {
		z = complex64(complex128(z) * step)
		total += complex128(z*z) / (step + complex128(z))
	}
	println(z, total)
}
