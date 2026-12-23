package main

type operation interface{ Send(int) }
type channel chan int

func (c channel) Send(n int) { c <- n }

type group struct{ operation }
type nested struct{ *group }

func main() {
	c := make(channel)
	w := nested{&group{c}}
	var a operation = w
	go a.Send(3)
	println(<-c)
	f := w.Send
	go f(4)
	println(<-c)
	g := (*nested).Send
	go g(&w, 5)
	println(<-c)
}
