package main

import (
	"bytes"
	"strings"
)

func main() {
	text := "A\xFF\x00b"
	println(strings.IndexByte(text, 255), strings.Contains(text, "\xFF"), len(strings.Repeat(text, 2)))
	data := []byte(text)
	println(bytes.IndexByte(data, 255), bytes.Equal(data, []byte(text)))
	result := bytes.Repeat(data, 2)
	data[0] = 'X'
	println(len(result), result[0], result[1], result[6], data[0])
	println(strings.Repeat(text, 2))
	println(bytes.Equal(nil, []byte{}))
	shared()
}

func shared() {
	buf := make([]byte, 10, 16)
	copy(buf, " Xdog,cat ")
	window := buf[2:10:11]
	s := bytes.TrimSpace(window)
	println(len(s), cap(s), &s[0] == &buf[2])
	s[0] = 'D'
	buf[6] = 'C'
	println(string(buf), string(s))
	chunks := bytes.Split(s, []byte(","))
	chunks[0][0] = 'F'
	chunks[1][1] = 'u'
	println(len(chunks), string(s), string(buf), &chunks[1][0] == &buf[6], cap(chunks[0]), cap(chunks[1]))
	var nilBytes []byte
	println(bytes.TrimSpace(nilBytes) == nil, bytes.TrimSpace([]byte{}) == nil)
	b := bytes.NewBuffer(buf[1:5:7])
	result := b.Bytes()
	result[0] = 'Q'
	buf[2] = 'T'
	println(string(buf[:5]), string(result), string(b.Bytes()), cap(result), &result[0] == &buf[1])
	refs := map[*byte]int{&buf[1]: 23}
	println(refs[&result[0]])
	arrays := map[*[2]byte]int{(*[2]byte)(buf[1:]): 29}
	println((*[2]byte)(result) == (*[2]byte)(buf[1:]), arrays[(*[2]byte)(result)])
}
