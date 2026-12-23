package main

func main() {
	s := "abcd"
	for i := 0; i < 12; i++ {
		s += s
	}
	b := []byte(s)
	println(len(b), s == string(b))
}
