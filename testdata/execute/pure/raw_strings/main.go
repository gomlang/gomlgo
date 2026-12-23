package main

type label string

func describe(s string) {
	println(len(s), s)
	for i, r := range s {
		println(i, r, s[i])
	}
	println(string([]rune(s)))
}

func main() {
	s := "界\xff\x00\xed\xa0\x80\xf0\x9f\x8c\x8d\xc3"
	describe(s)
	describe(s[1:2])
	describe(s[2 : len(s)-2])
	describe(s[2:2])
	println(s[0:1]+s[1:3] == "界", s[1:] < s, s > s[:3], s < s+"\x00")
	b := []byte(s)
	copyOfB := string(b[1:])
	b[1] = 0
	println(copyOfB == s[1:], s[1], b[1])
	table := map[label]int{label(copyOfB): 7}
	println(table[label(s[1:])], table[label(string(b[1:]))])
	buf := []byte{1, 2, 3, 4, 5, 6}
	println(copy(buf[1:3], s[1:]), buf[0], buf[1], buf[2], buf[3])
	println(copy(buf[:0], s), copy(buf[3:], s[:1]), buf[3], buf[4])
	var arr [8]byte
	println(copy(arr[1:6], s[:3]), string(arr[:]))
	joined := append(buf[:1], s[1:4]...)
	println(string(joined), string(buf))
	joined = append(joined, s...)
	println(string(joined[4:]) == s)
	var empty []byte
	println(copy(empty, s), string(empty), []byte("") == nil)
}
