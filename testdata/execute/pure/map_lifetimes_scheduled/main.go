package main

import "maps"

func publish(out chan map[int]int, resume chan bool) {
	m := map[int]int{0: 11, 1: 21}
	out <- m
	<-resume
	out <- m
	out <- maps.Clone(m)
}

func total(m map[int]int, out chan int, resume chan bool) {
	n := 0
	for _, value := range m {
		out <- value
		<-resume
		n += value
	}
	out <- n
}

func main() {
	out := make(chan map[int]int)
	resume := make(chan bool)
	go publish(out, resume)
	first := <-out
	first[1] = 29
	resume <- true
	second, copy := <-out, <-out
	delete(first, 0)
	println(len(second), second[1], len(copy), copy[0], copy[1])
	values := make(chan int)
	go total(copy, values, resume)
	copy = nil
	sum := 0
	for i := 0; i < 2; i++ {
		sum += <-values
		for j := 0; j < 100; j++ {
			temp := map[int]int{j: j}
			second[2] = temp[j]
		}
		resume <- true
	}
	println(sum, <-values, first[2])
}
