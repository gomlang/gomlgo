package main

func main() {
	x := make([]complex64, 200000)
	y := make([]complex128, 200000)
	var sum complex128
	for i := 0; i < len(x); i++ {
		x[i] = complex(float32(i), -3)
		y[i] = complex128(x[i])
		sum += y[i]
	}
	println(int(real(sum)), int(imag(sum)))
}
