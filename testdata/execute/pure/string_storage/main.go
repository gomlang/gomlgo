package main

type text string

func main() {
	var missing []text
	empty := make([]text, 0)
	println(missing == nil, empty == nil, len(empty), cap(empty))
	a := make([]text, 6, 13)
	a[1], a[2], a[3] = "你好", "A\x00B", "\xff"
	b := a[1:4]
	ptr := &b[1]
	n := copy(a[2:], b)
	println(n, len(*ptr), len(a[3]), len(a[4]), a[4][0])
	*ptr = "x"
	c := append(a[2:4], b...)
	println(&c[0] == ptr, c[2] == b[0], c[3], c[4] == b[2])
	clear(c[1:4])
	println(len(a[3]), len(a[4]), len(a[5]), len(a[6:7][0]))
	detached := append(c[:1:1], text("y"))
	*ptr = "z"
	println(detached[0], detached[1], a[2], c[0])
	plain := []string{"abc", "xyz", "end"}
	view := (*[2]string)(plain[1:])
	view[1] = "written"
	println(plain[2], &plain[2] == &view[1])
}
