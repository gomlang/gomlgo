package main

func main() {
	ch := make(chan struct{}, 50000)
	for i := 0; i < cap(ch); i++ {
		ch <- struct{}{}
	}
	println(len(ch), cap(ch))
	close(ch)
	sum := 0
	for range ch {
		sum++
	}
	println(len(ch), sum)
}
