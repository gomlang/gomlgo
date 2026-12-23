package main

func main() {
	ch := make(chan int)
	go func() {
		for i := 0; i < 30000; i++ {
			ch <- i
		}
		close(ch)
	}()
	sum := 0
	for v := range ch {
		sum += v
	}
	println(sum)
}
