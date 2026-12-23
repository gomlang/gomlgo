package main

type list []int
type dict map[int]int
type pair [2]int
type point struct{ X int }
type pointer *int
type transform func(int) int
type queue chan int

func unnamed(a []int, b map[int]int, c [2]int, d struct{ X int }, p *int, f func(int) int, ch <-chan int) {
	a[0]++
	b[0]++
	c[0]++
	d.X++
	*p++
	println(a[0], b[0], c[0], d.X, f(*p), <-ch)
}

func named(a list, b dict, c pair, d point, p pointer, f transform) {
	a[0]++
	b[0]++
	c[0]++
	d.X++
	*p++
	println(a[0], b[0], c[0], d.X, f(*p))
}

func variadic(xs ...int) {
	xs[0]++
	println(xs[0])
}

func main() {
	n := 1
	a := list{2}
	b := dict{0: 3}
	c := pair{4, 5}
	d := point{6}
	p := pointer(&n)
	f := transform(func(x int) int { return x * 2 })
	ch := make(queue, 1)
	ch <- 8
	unnamed(a, b, c, d, p, f, ch)
	named([]int(a), map[int]int(b), [2]int(c), struct{ X int }(d), &n, func(x int) int { return x + 1 })
	variadic(a...)
	println(n, a[0], b[0], c[0], d.X)
}
