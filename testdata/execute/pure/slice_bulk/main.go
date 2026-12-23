package main

type buffer struct {
	values [8]int
}

func main() {
	b := buffer{values: [8]int{2, 3, 4, 5, 6, 7, 8, 9}}
	v := b.values[1:7]
	saved := b
	n := copy(v[1:4], v)
	println(n, b.values[2], b.values[4], b.values[5], saved.values[4])
	v = append(v[:2], v[1:5]...)
	clear(v[1:3])
	println(b.values[0], v[0], v[1], v[2], v[3], v[4], v[5], b.values[7])
	bits := make([]bool, 5, 7)
	bits[0], bits[2] = true, true
	bits = append(bits, bits[:2]...)
	copy(bits[1:3], bits[2:])
	clear(bits[3:5])
	println(bits[0], bits[1], bits[2], bits[3], bits[4], bits[5], bits[6])
	short := make([]byte, 3)
	k := copy(short, "abcdef")
	println(k, string(short))
	short = append(short, "xyz"...)
	println(string(short))
	var empty []byte
	println(copy(empty, "abc"), copy(short, empty), copy(empty, empty))
	var zero []int
	clear(zero)
	println(append(zero, zero...) == nil)
}
