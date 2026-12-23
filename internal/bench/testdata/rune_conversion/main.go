package main

func main() {
	s := "a\x00b\xff呵!\xdf\xad😀"
	for i := 0; i < 11; i++ {
		s += s
	}
	total := 0
	for i := 0; i < 30; i++ {
		runes := []rune(s)
		runes[i] = -1
		total += len(string(runes))
	}
	println(total)
}
