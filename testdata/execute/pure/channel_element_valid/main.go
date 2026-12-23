package main

type Ch[T any] chan T

type Pending[T any] struct {
	value T
	queue chan [65536]byte
}

func create[T any]() chan T {
	return make(chan T, 3)
}

type Worker[T any] struct{ value T }

func (w Worker[T]) start() {
	if false {
		_ = make(chan [65536]byte)
	}
	_ = make(chan T)
}

func accept[T any]() {}

func afterPanic() {
	defer func() { recover() }()
	panic("test")
	_ = make(chan [65536]byte)
}

func main() {
	type Unused chan [65536]byte
	var _ chan [65536]byte
	afterPanic()
	_ = Worker[[65535]byte]{}
	accept[chan [65535]byte]()
	if false && make(chan [65536]byte) == nil {
	}
	if false {
		_ = accept[chan [65536]byte]
		_ = Worker[[65536]byte]{}
		_ = create[[65536]byte]()
		go func() { _ = make(chan [65536]byte) }()
		goto done
		_ = make(chan [65536]byte)
	done:
	}
	switch 1 {
	case 0:
		_ = make(chan [65536]byte)
	case 1:
	default:
		_ = create[[65536]byte]()
	}
	switch false {
	case true:
		_ = make(chan [65536]byte)
	}
	var c Ch[[65535]byte]
	println(c == nil)
	println(cap(create[[65535]byte]()))
	println(cap(create[[0][65536]byte]()))
	println(cap(make(chan *[65536]byte, 1)))
}
