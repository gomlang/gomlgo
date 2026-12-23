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
}
