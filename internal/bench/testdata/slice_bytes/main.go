package main

func main() {
	text := "abcd"
	for range 16 {
		text += text
	}
	src := []byte(text)
	dst := make([]byte, len(src), len(src)*2)
	copy(dst, src)
	dst = append(dst, dst...)
	clear(src)
	println(len(dst), text == string(dst[len(text):]), src[0])
}
