package main

import (
	"encoding/hex"
	stream "io"
	process "os"
)

func main() {
	println(hex.ErrLength.Error(), stream.EOF.Error(), len(process.Args))
}
