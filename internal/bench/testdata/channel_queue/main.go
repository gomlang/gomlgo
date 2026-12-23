package main

func main() {
	ch := make(chan int, 127)
	sum := 0
	for i := 0; i < 31; i++ {
		ch <- i
	}
	for round := 0; round < 500; round++ {
		for i := 0; i < 96; i++ {
			ch <- round + i
		}
		for i := 0; i < 96; i++ {
			sum += <-ch
		}
	}
	close(ch)
	for v := range ch {
		sum += v
	}
	println(sum)
}
