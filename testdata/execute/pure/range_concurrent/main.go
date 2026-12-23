package main

func threaded(yield func(int) bool) {
	done := make(chan bool)
	for i := 0; i < 4; i++ {
		go func() { done <- yield(i) }()
		if !<-done {
			break
		}
	}
}

func spawn() int {
	s := 0
	out := make(chan int)
	for x := range threaded {
		defer println("body", x)
		go func() { out <- x + 1 }()
		s += <-out
		if x == 2 {
			break
		}
	}
	return s
}

func late() {
	signal := make(chan bool)
	for x := range func(y func(int) bool) {
		go func() {
			defer func() { signal <- recover() != nil }()
			<-signal
			y(2)
		}()
		y(1)
	} {
		println("active", x)
		break
	}
	signal <- true
	println("late", <-signal)
}

func closed(c chan int) {
	for range threaded {
		defer close(c)
		break
	}
	c <- 3
}

func main() {
	println(spawn())
	late()
	c := make(chan int, 1)
	closed(c)
	println(<-c)
	_, ok := <-c
	println(ok)
}
