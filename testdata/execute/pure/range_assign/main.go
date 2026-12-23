package main

func main() {
	a := []int{2, 3}
	var b [2]int
	n := 0
	next := func() int { idx := n; n++; a[idx] = 90; return idx }
	for _, b[next()] = range a {
	}
	println(b[0], b[1], n)
	m := map[int]int{}
	i := 0
	for i, m[i] = range []int{1, 2, 3} {
	}
	println(i, m[0], m[1], len(m))
	var k, v any
	for k, v = range "az" {
		println(k.(int), v.(rune))
	}
	for k, v = range map[int]string{4: "x"} {
		println(k.(int), v.(string))
	}
	for k = range int(2) {
		println(k.(int))
	}
	c := make(chan int, 2)
	c <- 7
	c <- 8
	close(c)
	for v = range c {
		println(v.(int))
	}
}
