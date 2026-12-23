package main

import (
	. "io"
	stream "io"
)

var eof = stream.EOF

func main() {
	println(EOF != nil, stream.EOF != nil, eof != nil)
	println(EOF.Error(), eof.Error())
	println(EOF == eof, stream.EOF == any(eof))
}
