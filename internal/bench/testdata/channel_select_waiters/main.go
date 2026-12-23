package main

func main() {
	stop := make(chan struct{})
	ready := make(chan struct{})
	for i := 0; i < 64; i++ {
		go func() {
			ready <- struct{}{}
			select {
			case <-stop:
			case <-stop:
			}
		}()
	}
	for i := 0; i < 64; i++ {
		<-ready
	}
	in := make(chan int)
	out := make(chan int)
	go func() {
		for i := 0; i < 1000; i++ {
			select {
			case in <- i:
			case <-stop:
				return
			}
		}
		close(in)
	}()
	sum := 0
	for {
		select {
		case i, ok := <-in:
			if !ok {
				close(stop)
				println(sum)
				return
			}
			sum += i
		case <-out:
			panic("unexpected receive")
		}
	}
}
