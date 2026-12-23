package main

type Holder[T any] struct{ value T }

func (h Holder[T]) queue() chan T {
	return make(chan T)
}

func main() {
	_ = Holder[[65536]byte]{}
}
