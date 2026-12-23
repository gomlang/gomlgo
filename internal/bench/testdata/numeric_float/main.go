package main

func main() {
	x, y := float32(0.25), float32(0.75)
	var total float64
	for i := 0; i < 24000; i++ {
		x, y = x+y/256, y-x/256
		a, b := float64(max(x, y)), float64(min(x, y))
		total += (a - b) / (1 + a*a + b*b)
	}
	println(x, y, total)
}
