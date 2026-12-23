package main

import "strings"

func main() {
	stop := make(chan struct{})
	ready := make(chan struct{})
	for i := 0; i < 1024; i++ {
		go func() {
			ready <- struct{}{}
			<-stop
		}()
	}
	for i := 0; i < 1024; i++ {
		<-ready
	}
	sum := 0
	for i := 0; i < 3000; i++ {
		sum += strings.IndexByte("gomlgo", 'm')
	}
	close(stop)
	println(sum)
}
