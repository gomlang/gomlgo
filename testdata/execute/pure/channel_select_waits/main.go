package main

func wait(shared, own, done chan int) {
	select {
	case v := <-shared:
		done <- v
	case v := <-own:
		done <- v
	case v := <-shared:
		done <- v
	}
}

func main() {
	shared := make(chan int)
	first := make(chan int)
	second := make(chan int)
	third := make(chan int)
	done := make(chan int, 3)
	go wait(shared, first, done)
	go wait(shared, second, done)
	go wait(shared, third, done)
	second <- 22
	first <- 11
	third <- 33
	println(<-done + <-done + <-done)
	select {
	case shared <- 0:
		panic("unexpected waiter")
	default:
		println("clear")
	}
}
