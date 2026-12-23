package main

func accumulate() (sum int) {
	for i := 0; i < 50000; i++ {
		defer func(v int) { sum += v }(i)
	}
	return
}

func main() {
	println(accumulate())
}
