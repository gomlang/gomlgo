package main

func sum(m map[int]int, c chan int) {
	n := 0
	for i := 0; i < 100; i++ {
		for k, v := range m {
			n += k * v
		}
	}
	c <- n
}

func main() {
	done := make(chan int)
	go sum(map[int]int{1: 3, 2: 5}, done)
	println(<-done)
}
