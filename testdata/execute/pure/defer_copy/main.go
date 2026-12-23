package main

func shift(values []int, text []byte) {
	defer copy(values[1:], values[:2])
	defer copy(text, "done")
	defer copy([]int(nil), values)
	values[0] = 99
	values = nil
	text = nil
}

func main() {
	s := []int{1, 2, 3}
	b := []byte("wait")
	shift(s, b)
	println(s[0], s[1], s[2], string(b))
}
