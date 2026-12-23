package main

var calls int

func source() *[3]int { calls++; return nil }
func numbers() [3]int { calls++; return [3]int{1, 2, 3} }
func faulty() {
	defer func() { println(recover() != nil) }()
	for i, v := range source() {
		println(i, v)
	}
}
func main() {
	const count = len([2]func(){func() { println("unused") }})
	println(count)
	var nilp *[3]int
	n := 0
	for range nilp {
		n++
	}
	for i := range *nilp {
		n += i
	}
	for i, _ := range nilp {
		n += i
	}
	println(n, calls)
	for i := range source() {
		n += i
	}
	for range numbers() {
		n++
	}
	println(n, calls)
	var empty *[0]int
	for i, v := range empty {
		println(i, v)
	}
	var short []int
	for i := range [3]int(short) {
		n += i
	}
	println(n)
	for range [2]int{1, len("x")} {
		n++
	}
	println(n)
	c := make(chan *[3]int, 1)
	c <- nil
	for i := range <-c {
		n += i
	}
	println(n, len(c))
	faulty()
	println(calls)
}
