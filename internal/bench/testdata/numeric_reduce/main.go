package main

func score(n int) float64 {
	var total float64
	weight := 1.0
	for i := 0; i < n; i++ {
		value := float64(i%97) / 96
		total += value * weight
		weight *= 0.99998
	}
	return total
}

func main() { println(score(60000)) }
