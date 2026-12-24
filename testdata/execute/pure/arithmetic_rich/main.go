package main

type Pair complex128
type Signal complex64
type Score int16

func main() {
	x, y := Signal(1+2i), Pair(1+1i/256)
	var total Pair
	for i := 0; i < 4; i++ {
		z := Pair(x) * y
		x = Signal(z)
		total += (Pair(x*x) + 1i) / (y + z)
		copy := z
		y = copy
	}
	println(x, y, total)
	a, b := float32(0.25), float32(0.75)
	var sum float64
	for i := 0; i < 4; i++ {
		a, b = a+b/2, b-a/2
		hi, lo := float64(max(a, b)), float64(min(a, b))
		sum += (hi - lo) / (1 + hi*hi + lo*lo)
	}
	println(a, b, sum)
	var best Score
	for i := range 5 {
		best += min(Score(i)-2, max(best, Score(i)))
	}
	println(best)
}
