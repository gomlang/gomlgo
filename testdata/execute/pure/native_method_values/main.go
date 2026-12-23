package main

import (
	"bytes"
	. "io/fs"
)

type Holder struct{ *bytes.Buffer }

func nilValueReceiver() {
	defer func() { println(recover().(error).Error()) }()
	regular := (*FileMode).IsRegular
	regular(nil)
}

func main() {
	nilValueReceiver()
	b := bytes.NewBuffer([]byte("first"))
	captured := b.Bytes
	b = bytes.NewBuffer([]byte("next"))
	expression := (*bytes.Buffer).Bytes
	println(captured != nil, string(captured()), string(expression(b)))
	var value bytes.Buffer
	changed := value.Bytes
	value = *b
	println(string(changed()))
	h := Holder{b}
	bound := h.Bytes
	promoted := Holder.Bytes
	println(string(bound()), string(promoted(h)))
	mode := FileMode(0)
	regular := mode.IsRegular
	mode = ModeDir
	check := FileMode.IsRegular
	checkPtr := (*FileMode).IsRegular
	println(regular(), check(mode), checkPtr(&mode))
	var missing *bytes.Buffer
	read := missing.Bytes
	println(read != nil)
	defer func() { println(recover() != nil) }()
	_ = read()
}
