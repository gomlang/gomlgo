package main

import (
	"context"
	. "io"
	process "os"
)

func main() {
	process.Stdout = process.Stderr
}

func takeAddress() {
	_ = &(context.Canceled)
}

func assignDot() {
	EOF = nil
}
