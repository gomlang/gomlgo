package main

func main() {
	ch := make(chan int, 1)
	var nilch chan int
	sum := 0
	for i := 0; i < 30000; i++ {
		select {
		case ch <- i:
		case nilch <- i:
		default:
			panic("send blocked")
		}
		select {
		case v := <-ch:
			sum += v
		case <-nilch:
		default:
			panic("receive blocked")
		}
	}
	println(sum)
}
