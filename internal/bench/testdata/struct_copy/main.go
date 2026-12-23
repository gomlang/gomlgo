package main

type Pair struct {
	x int
	y string
}

func main() {
	s := make([]Pair, 8192, 16384)
	d := make([]Pair, 16384)
	sum := 0
	for i := 0; i < 300; i++ {
		s = s[:8192]
		s[9] = Pair{i + 10, "Hello"}
		s = append(s, s...)
		sum += copy(d[2:], s)
		sum += len(d[8203].y) + d[11].x
		clear(s)
	}
	println(sum, d[11].x, d[11].y)
}
