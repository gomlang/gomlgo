package main

type named []uint16
type item struct{ n int }

func main() {
	var empty []int
	println(append(empty) == nil, append(empty, empty...) == nil)
	v := named{1, 2, 3, 4, 5, 6}
	a := append(v[1:2], v[3], v[2], v[1])
	println(len(a), a[0], a[1], a[2], a[3], v[4])
	b := append(v[:1], v[:4]...)
	c := append(v[:2:2], v[:3]...)
	c[0] = 57
	println(b[0], b[1], b[2], b[3], b[4], c[0], c[1], c[4])
	list := [5]item{{1}, {2}, {3}}
	copied := append(list[:1], list[2], list[1])
	println(list[1].n, list[2].n, &copied[1] == &list[1])
	data := []item{{10}, {20}, {30}}
	y := append(data[:0], data[1], data[0])
	println(y[0].n, y[1].n)
	bytes := append([]byte{0}, "a\xffb"...)
	flags := append(make([]bool, 0, 6), true, false, true)
	f := append([]float32{1}, 2.5, -5.25)
	z := append([]struct{}(nil), struct{}{}, struct{}{})
	println(len(bytes), bytes[2], flags[0], flags[1], f[1]+f[2], len(z))
}
