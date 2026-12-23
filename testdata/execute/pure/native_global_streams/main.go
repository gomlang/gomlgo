package main

import (
	"fmt"
	stream "io"
	process "os"
)

func main() {
	if len(process.Args) == 2 && process.Args[1] == "copy" {
		buffer := make([]byte, 4)
		for {
			n, err := process.Stdin.Read(buffer)
			if n > 0 {
				written, writeErr := process.Stdout.Write(buffer[:n])
				if writeErr != nil || written != n {
					panic("short write")
				}
			}
			if err == stream.EOF {
				return
			}
			if err != nil {
				panic(err)
			}
		}
	}
	fmt.Fprintln(process.Stdout, len(process.Args))
	n, err := stream.ReadFull(process.Stdin, nil)
	fmt.Fprintln(process.Stdout, n, err == nil)
	stream.WriteString(process.Stdout, "out\n")
	fmt.Fprintln(process.Stderr, "stderr")
	process.Stdout.WriteString("via method\n")
	n, err = stream.WriteString(stream.Discard, "done")
	fmt.Fprintln(process.Stdout, n, err == nil)
}
