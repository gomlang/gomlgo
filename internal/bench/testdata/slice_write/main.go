package main

func main() {
	s := make([]int, 16384)
	for i := range s {
		s[i] = i * 3
	}
	println(s[16383])
}
