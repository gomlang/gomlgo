package main

import (
	stream "io"
	process "os"
)

func main() {
	println(stream.ErrUnexpectedEOF != nil, process.Stderr != nil)
	println(stream.ErrUnexpectedEOF.Error(), len(process.Args))
}
