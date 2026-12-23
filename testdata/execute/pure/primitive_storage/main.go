package main

type flag bool
type octet byte

func invalid(n int, bytes bool) {
	defer func() { println(recover() != nil) }()
	if bytes {
		println(len(make([]byte, n)))
	} else {
		println(len(make([]bool, n)))
	}
}

func main() {
	x := make([]flag, 6, 9)
	x[1], x[3], x[5] = true, true, true
	y := x[1:5]
	println(copy(y[1:], y))
	println(copy(y, y[2:]))
	x = append(x, y[1:]...)
	p := &x[3]
	clear(x[4:7])
	*p = true
	for _, v := range x {
		println(v)
	}
	var data []octet
	data = append(data, 1, 2, 3, 4)
	q := &data[2]
	println(copy(data, data[1:]))
	clear(data[2:])
	*q = 9
	println(data[0], data[1], data[2], data[3])
	invalid(int(^uint(0)>>1), false)
	invalid(int(^uint(0)>>1), true)
}
