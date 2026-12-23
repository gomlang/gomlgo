package main

func main() {
	a := make(chan int, 1)
	b := make(chan int, 1)
	c := make(chan int, 1)
	var disabled chan int
	total := 0
	for n := 0; n < 12; n++ {
		select {
		case <-disabled:
			panic("disabled channel")
		default:
		}
		select {
		case a <- n:
		default:
			panic("empty channel blocked")
		}
		b <- n + 10
		c <- n + 20
		select {
		case v := <-a:
			total += v
			<-b
			<-c
		case v := <-b:
			total += v
			<-c
			<-a
		case v := <-c:
			total += v
			<-a
			<-b
		}
	}
	println(total)
}
