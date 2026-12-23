package main

func main() {
	ch := make(chan int)
	go func() {
		for n := 3; n >= 0; n-- {
			ch <- n
		}
		close(ch)
	}()
	defer func() { println("recovered", recover() != nil) }()
	sum := 0
	for n := range ch {
		sum += 120/n + 2
		println(sum)
	}
}
