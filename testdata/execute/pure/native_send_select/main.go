package main

var channel chan int
var closedChannel chan int
var nilChannel chan int
var evaluations int

func value() int {
	evaluations++
	return 19
}

func closedSend() {
	defer func() { println("recovered", recover() != nil) }()
	select {
	case closedChannel <- 1:
		println("wrong closed")
	default:
		println("wrong default")
	}
}

func main() {
	if channel == nil {
		channel = make(chan int, 1)
	}
	if closedChannel == nil {
		closedChannel = make(chan int)
		close(closedChannel)
	}
	local := make(chan int)
	select {
	case channel <- value():
		println("sent")
	case <-local:
		println("wrong local")
	}
	select {
	case channel <- value():
		println("wrong full")
	default:
		println("full")
	}
	println(<-channel, evaluations)
	channel <- 7
	println(<-channel)
	select {
	case nilChannel <- value():
		println("wrong nil")
	default:
		println("nil", evaluations)
	}
	closedSend()
	started := make(chan int)
	go func() { <-started; local <- 4 }()
	channel <- 9
	started <- 1
	select {
	case channel <- value():
		println("wrong blocked")
	case n := <-local:
		println("local", n)
	}
	println(<-channel, evaluations)
	select {
	case <-channel:
		println("wrong extra")
	default:
		println("single")
	}
}
