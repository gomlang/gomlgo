package main

func main() {
	ch := make(chan int, 1)
	sum := 0
	for i := 0; i < 50000; i++ {
		ch <- i
		sum += <-ch
	}
	println(sum)
}
