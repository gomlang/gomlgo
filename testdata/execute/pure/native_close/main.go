package main

var channel chan int
var nilChannel chan int
var deferredChannel chan int
var spawnedChannel chan int

func closeAgain() {
	defer func() { println("repeat", recover() != nil) }()
	close(channel)
}

func closeNil() {
	defer func() { println("nil", recover() != nil) }()
	defer close(nilChannel)
}

func closeLater(ch chan int) {
	defer close(ch)
	ch = nil
}

func main() {
	if channel == nil {
		channel = make(chan int, 1)
	}
	if deferredChannel == nil {
		deferredChannel = make(chan int)
	}
	if spawnedChannel == nil {
		spawnedChannel = make(chan int)
	}
	channel <- 42
	close(channel)
	n, ok := <-channel
	println("drain", n, ok)
	n, ok = <-channel
	println("closed", n, ok)
	closeAgain()
	closeNil()
	closeLater(deferredChannel)
	select {
	case v, open := <-deferredChannel:
		println("deferred", v, open)
	default:
		println("wrong default")
	}
	go close(spawnedChannel)
	v, open := <-spawnedChannel
	println("spawned", v, open)
}
