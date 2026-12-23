package main

func main() {
	ch := make(chan int, 1)
	ch <- 11
	go func() {
		ch <- 22
	}()
	go func() {
		var absent chan int
		select {
		case ch <- 33:
		case <-absent:
			panic("nil channel selected")
		}
	}()
	println(<-ch)
	println(<-ch + <-ch)
	println(len(ch))
}
