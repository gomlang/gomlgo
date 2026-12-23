package main

func create[T any]() chan T {
	return make(chan T)
}

func main() {
	_ = create[[65536]byte]()
}
