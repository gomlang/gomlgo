package main

func main() {
	x := float32(0.1)
	println(float64(x) == 0.10000000149011612)
	tiny := float32(0x1p-149)
	println(float64(tiny) == 0x1p-149)
	midpoint := 1.0000000596046448
	above := 1.000000059604645
	println(float32(midpoint) == 1, float32(above) == 0x1.000002p0)
	huge := 1e100
	positive := float32(huge)
	negative := float32(-huge)
	println(positive > 0, positive+1 == positive, negative < 0, negative-1 == negative)
	zero := float32(0)
	negativeZero := zero / -1
	println(1/float64(negativeZero) < 0)
	wideZero := float64(0)
	negativeWideZero := wideZero / -1
	println(1/float32(negativeWideZero) < 0)
	nan := zero / zero
	println(nan != nan, float64(nan) != float64(nan))
	wideNan := wideZero / wideZero
	println(float32(wideNan) != float32(wideNan))
	println(float64(x+x) == 0.20000000298023224)
}
