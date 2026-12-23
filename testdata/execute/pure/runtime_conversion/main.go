package main

type items []int
type more []int
type index map[string]int
type number int
type other int
type transform func(int) int
type a struct {
	X int `json:"x"`
}
type b struct {
	X int `json:"y"`
}
type xy [2]int
type pair [2]int

func main() {
	s := []int(nil)
	m := index(nil)
	f := transform(nil)
	p := (*number)(nil)
	c := (chan int)(nil)
	i := any(nil)
	println(s == nil, m == nil, f == nil, p == nil, c == nil, i == nil)
	var boxed any = items(nil)
	println(boxed == nil, boxed.(items) == nil)
	q := new([]int(nil))
	*q = append(*q, 11)
	println((*q)[0])
	data := items{1, 2, 3, 4}
	view := more(data[1:3:4])
	view[0] = 9
	view = append(view, 8)
	println(data[1], data[3], len(view), cap(view))
	table := map[string]int{"x": 2}
	alias := index(table)
	alias["x"]++
	println(table["x"])
	n := number(17)
	ptr := (*other)(&n)
	*ptr++
	println(n, *ptr)
	left := a{6}
	right := b(left)
	right.X++
	src := xy{3, 4}
	dst := pair(src)
	dst[1]++
	println(left.X, right.X, src[1], dst[1])
	offset := 4
	g := transform(func(x int) int { return x + offset })
	offset = 5
	println(g(10))
	x := 0.1
	y := -0.2
	z := complex(x, y)
	narrow := complex64(z)
	wide := complex128(narrow)
	println(real(narrow) == float32(x), imag(narrow) == float32(y))
	println(real(wide) == float64(float32(x)), imag(wide) == float64(float32(y)))
}
