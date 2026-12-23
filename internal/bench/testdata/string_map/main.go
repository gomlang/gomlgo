package main

func main() {
	s := "abc\x00界\xff"
	for i := 0; i < 11; i++ {
		s += s
	}
	table := map[string]int{s: 1, s[1:]: 2}
	total := 0
	for i := 0; i < 20000; i++ {
		total += table[s] + table[s[1:]]
	}
	println(total)
}
