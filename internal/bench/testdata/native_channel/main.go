package main

import "context"

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	done := ctx.Done()
	cancel()
	n := 0
	for i := 0; i < 100000; i++ {
		if _, ok := <-done; !ok {
			n++
		}
	}
	println(n)
}
