package main

var channel chan int
var nilChannel chan int

func send(ch chan<- int, n int) {
	ch <- n
}

func receive(ch <-chan int) int {
	return <-ch + 1
}

func main() {
	if channel == nil {
		channel = make(chan int, 1)
	}
	to := (chan<- int)(channel)
	from := (<-chan int)(channel)
	var zero chan int
	other := make(chan int)
	println(to == channel, channel == from, nilChannel == zero, channel == other, other != channel)
	println(channel != nil, nilChannel == nil, len(nilChannel), cap(nilChannel))
	send(channel, 40)
	println(len(from), cap(to), receive(channel))
	to <- 5
	select {
	case v, ok := <-from:
		println(v*2, ok)
	default:
		println("wrong default")
	}
	to <- 7
	close(to)
	total := 0
	for v := range from {
		total += v
	}
	v, ok := <-channel
	println(total, v+1, ok, len(channel), cap(channel))
}
