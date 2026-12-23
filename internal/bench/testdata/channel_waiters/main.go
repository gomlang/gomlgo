package main

func main() {
	stop := make(chan struct{})
	ready := make(chan struct{})
	for i := 0; i < 64; i++ {
		go func() {
			ready <- struct{}{}
			<-stop
		}()
	}
	for i := 0; i < 64; i++ {
		<-ready
	}
	ch := make(chan int, 1)
	sum := 0
	for i := 0; i < 1000; i++ {
		ch <- i
		sum += <-ch
	}
	close(stop)
	println(sum)
}
