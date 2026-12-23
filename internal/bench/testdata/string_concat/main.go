package main

func main() {
	var s string
	for i := 0; i < 6000; i++ {
		s += "a\x00\xffb"
	}
	println(len(s), s[1001], s[len(s)-2])
}
