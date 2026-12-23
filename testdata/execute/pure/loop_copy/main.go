package main

func main() {
	ints := []int{1, 2, 3, 4}
	buf := make([]byte, 4, 7)
	var values []int
	m := map[int]int{1: 2}
	total := 0
	for i := 0; i < 17; i++ {
		total += copy(ints[1:], ints)
		total += copy(buf, "abcd")
		total += copy(values, ints)
		total += cap(buf) + len(ints) + len(m)
		clear(buf[1:3])
		clear(values)
		clear(m)
		m[i] = ints[1]
	}
	println(total, buf[0], buf[2], buf[3], ints[3], m[16])
}
