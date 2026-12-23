package main

type Padded struct {
	data [65535]byte
	end  struct{}
}

var queues []*chan Padded

func main() {}
