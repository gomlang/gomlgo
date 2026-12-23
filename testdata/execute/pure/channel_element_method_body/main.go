package main

type Worker[T any] struct{ value T }

func (w Worker[T]) start() {
	_ = make(chan T)
}

func main() {
	_ = Worker[[65536]byte]{}
}
