package main

func main() {
	n := ^uint64(0)
	_ = make(chan byte, n)
}
