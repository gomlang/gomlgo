package main

func signal(done chan bool, s []int) {
	defer close(done)
	defer copy(s[1:], s[:2])
	defer copy(s, []int{4, 5})
}

func main() {
	done := make(chan bool)
	s := []int{1, 2, 3}
	go copy([]byte(nil), "ok")
	go signal(done, s)
	<-done
	println(s[0], s[1], s[2])
}
