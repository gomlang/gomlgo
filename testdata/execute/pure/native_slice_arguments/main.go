package main

import (
	"bytes"
	"io"
)

func fill(data []byte, text string, done chan<- bool) {
	n, err := io.ReadFull(bytes.NewReader([]byte(text)), data)
	done <- n == len(data) && err == nil
}

func main() {
	read := io.ReadFull
	var absent []byte
	n, err := read(bytes.NewReader(nil), absent)
	println(n, err == nil, absent == nil)
	source := []byte("a,bc")
	data := []byte("[....]")
	n, err = read(bytes.NewReader(source), data[1:5])
	println(n, err == nil, string(data))
	replace := bytes.ReplaceAll
	println(string(replace(data, source[:1], absent)), string(replace(data, source[1:2], source[2:])))
	split := bytes.Split
	parts := split(data[1:5], source[1:2])
	parts[1][0] = 'B'
	data[1] = 'A'
	println(&parts[1][0] == &data[3], string(data), string(parts[0]), string(parts[1]))
	done := make(chan bool, 2)
	go fill(data[:2], "Go", done)
	go fill(data[2:], "Lang", done)
	first, second := <-done, <-done
	println(first, second, string(data))
}
