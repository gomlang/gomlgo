package main

type link struct {
	n    int
	next *link
	data []int
}

func makeLink(v int) (*link, *int) {
	x := new(link)
	*x = link{v, x, []int{v + 1, v + 2}}
	return x, &x.data[1]
}
func main() {
	x, p := makeLink(1)
	m := map[*int]int{p: 6, &x.n: 7}
	*p++
	x.n = 10
	y := new(11)
	*y++
	var a int
	m[&a] = 3
	m[y] = 5
	for i := 0; i < 512; i++ {
		z, q := makeLink(i)
		*q++
		if i%256 == 0 {
			println(z.next.n, *q)
		}
	}
	println(x.next == x, x.n, *p, m[&x.data[1]], m[&x.next.n], *y, m[y], m[&a], len(m))
	x.data = append(x.data, 13)
	*p = 18
	println(x.data[1], *p, p == &x.data[1])
	arr := new([4]int{2, 4, 6, 8})
	sl := arr[1:]
	*arr = [4]int{3, 5, 7, 9}
	sl[0]++
	println(sl[0], arr[1], &sl[0] == &arr[1])
}
