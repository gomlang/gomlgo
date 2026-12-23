package main

func main() {
	sum := 0
	for i := 0; i < 10000; i++ {
		ch := make(chan int, 32)
		ch <- i
		sum += <-ch
	}
	println(sum)
}
