package main

import (
	"fmt"
	stream "io"
	process "os"
)

func main() {
	fmt.Fprintln(process.Stdout, len(process.Args))
	n, err := stream.ReadFull(process.Stdin, nil)
	fmt.Fprintln(process.Stdout, n, err == nil)
	stream.WriteString(process.Stdout, "out\n")
	fmt.Fprintln(process.Stderr, "stderr")
	process.Stdout.WriteString("via method\n")
	n, err = stream.WriteString(stream.Discard, "done")
	fmt.Fprintln(process.Stdout, n, err == nil)
}
