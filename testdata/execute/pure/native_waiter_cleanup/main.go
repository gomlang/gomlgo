package main

var channel chan int

func main() {
	go func() { channel <- 1 }()
	for {
	}
}
