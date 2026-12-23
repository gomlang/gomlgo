package main

import (
	"bytes"
	"strings"
)

func main() {
	sum := 0
Rows:
	for line := range strings.Lines("a b\nq r\ns t\n") {
		for field := range strings.FieldsSeq(line) {
			if field == "r" {
				break Rows
			}
			println(field)
			sum += len(field)
		}
	}
	println("sum", sum)
	for field := range strings.FieldsFuncSeq("猫-A2Z", func(r rune) bool { return r == '-' || r == '2' }) {
		println(field)
	}
	for part := range strings.SplitAfterSeq("x/y/z", "/") {
		println(part)
	}
	for part := range strings.SplitSeq("x/y/z", "/") {
		println(part)
		break
	}
	for line := range bytes.Lines([]byte("x y\nz\n")) {
		for word := range bytes.FieldsSeq(line) {
			println(string(word))
		}
	}
	for field := range bytes.FieldsFuncSeq([]byte("hello,world"), func(r rune) bool { return r == ',' }) {
		println(string(field))
	}
	for part := range bytes.SplitAfterSeq([]byte("a:b"), []byte(":")) {
		println(string(part))
	}
	for part := range bytes.SplitSeq([]byte("a:b"), []byte(":")) {
		println(string(part))
	}
}
