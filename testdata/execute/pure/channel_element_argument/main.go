package main

func accept[T any]() {}

func main() {
	_ = accept[chan [65536]byte]
}
