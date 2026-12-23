package main

func compare(s []int, m map[int]int, ch chan int, fn func()) {
	println(s == nil, nil != s, m == nil, nil != m)
	println(nil == ch, ch != nil, nil == fn, fn != nil)
	println(any(s) == nil, nil == any(m), any(ch) != nil, nil != any(fn))
}

func main() {
	compare(nil, nil, nil, nil)
	ch := make(chan int)
	close(ch)
	compare(make([]int, 0), make(map[int]int), ch, func() {})
	compare([]int{}, map[int]int{}, make(chan int, 1), main)
}
