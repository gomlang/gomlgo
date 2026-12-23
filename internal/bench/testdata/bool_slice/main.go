package main

func main() {
	b := make([]bool, 1000000)
	step := 1
	for i := 0; i < 1000000; i += step {
		b[i] = true
	}
	sum := 0
	for i := 0; i < 1000000; i++ {
		if b[i] {
			sum++
		}
	}
	println(sum)
}
