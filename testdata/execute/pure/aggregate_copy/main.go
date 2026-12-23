package main

type member struct {
	name string
	data [24]int
	ptr  *int
}

type table [32]member
type holder struct{ rows table }

func main() {
	var a table
	x := 17
	a[1] = member{"one", [24]int{1: 42}, &x}
	a[2] = member{"two", [24]int{1: 73}, &x}
	a[3].name = "three"
	s := a[:]
	snapshot := a
	n := copy(s[2:10], s[:8])
	*s[3].ptr = 19
	s[3].data[1]++
	println(n, x, s[3].name, s[3].data[1], a[1].data[1], snapshot[2].name, *snapshot[2].ptr)
	b := a
	n = copy(a[1:6], a[3:8])
	println(n, s[1].name, s[1].data[1], s[2].name, b[2].name, b[4].name)
	d := make([]member, len(a), 2*len(a))
	copy(d, s)
	d = append(d, d...)
	d[1].data[1]++
	p := &d[2].data[1]
	copy(d[2:7], d[1:6])
	println(d[33].data[1], d[1].data[1], d[2].name, *p, s[1].data[1])
	n = copy(s[4:9], d[1:6])
	old := a
	clear(d[:7])
	clear(s[1:7])
	*p = 31
	println(n, old[4].data[1], s[4].data[1], *p, d[1].ptr == nil, d[7].ptr == nil)
	var h holder
	h.rows = old
	initial := h
	view := h.rows[:]
	copy(view[1:], d[32:])
	clear(view[1:3])
	println(initial.rows[4].name, initial.rows[4].data[1], h.rows[2].name, h.rows[4].name)
	var ar [2048]int
	arr := ar[:]
	arr[6] = 15
	orig := ar
	copy(arr[10:], arr)
	arr[16]++
	clone := ar
	clear(arr)
	println(ar[6], clone[16], orig[6], orig[16])
}
