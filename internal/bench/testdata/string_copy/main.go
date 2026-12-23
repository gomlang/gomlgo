package main

func main() {
	s := "abc\x00界\xff"
	for i := 0; i < 12; i++ {
		s += s
	}
	b := make([]byte, len(s))
	total := 0
	for i := 0; i < 8000; i++ {
		total += copy(b, s) + int(b[i])
	}
	println(total, string(b) == s)
}
