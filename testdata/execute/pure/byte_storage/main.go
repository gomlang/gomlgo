package main

type octet uint8

func main() {
	s := "a\x00\xffb☀"
	b := []byte(s)
	snapshot := string(b)
	b[0] = 'X'
	println(s[0], snapshot[0], b[0], len(b), b[2])
	dst := make([]byte, 4, 10)
	n := copy(dst, s)
	println(n, dst[1], dst[2])
	dst = append(dst, dst...)
	copy(dst[1:], dst)
	println(dst[1], dst[2], dst[3], dst[4], dst[5])
	copy(dst, dst[2:5])
	println(dst[0], dst[1], dst[2])
	view := (*[2]byte)(dst[1:])
	*view = [2]byte{100, 101}
	println(string(dst[1:3]), view[1], &dst[1] == &view[0])
	p := &dst[2]
	clear(dst[1:4])
	println(*p, view[0], dst[5])
	*p = 'z'
	println(view[1])
	old := dst
	dst = append(dst, "more"...)
	dst[0] = 80
	println(old[0], dst[0], string(dst[8:]), len(dst))
	c := []octet("hello")
	c[1] = 80
	copy(c[1:], c[:4])
	println(string(c), string([]rune(string(c))))
	a := [3]byte{0, 127, 255}
	copy(a[1:], dst[1:3])
	println(a[0], a[1], a[2])
	var nilBytes []byte
	println(append(nilBytes, ""...) == nil, []byte("") == nil)
}
