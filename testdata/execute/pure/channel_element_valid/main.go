package main

type Ch[T any] chan T

type Pending[T any] struct {
	value T
	queue chan [65536]byte
}

func create[T any]() chan T {
	return make(chan T, 3)
}

func main() {
	type Unused chan [65536]byte
	var _ chan [65536]byte
	if false {
		_ = make(chan [65536]byte)
	}
	var c Ch[[65535]byte]
	println(c == nil)
	println(cap(create[[65535]byte]()))
	println(cap(create[[0][65536]byte]()))
	println(cap(make(chan *[65536]byte, 1)))
}
