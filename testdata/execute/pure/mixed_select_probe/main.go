package main

import "context"

func main() {
	local := make(chan int)
	done := context.Background().Done()
	select {
	case <-local:
		println("local")
	case <-done:
		println("native")
	}
}
