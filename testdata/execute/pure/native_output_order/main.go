package main

import (
	"fmt"
	"os"
	"strings"
)

func main() {
	print("before", " ")
	fmt.Fprintln(os.Stderr, "host")
	mapped := strings.Map(func(r rune) rune {
		println("callback", r)
		fmt.Fprintln(os.Stderr, "host", r)
		return r
	}, "ab")
	fmt.Fprintln(os.Stderr, mapped)
	println("end")
	if len(os.Args) > 1 {
		defer println("cleanup")
		switch os.Args[1] {
		case "exit":
			os.Exit(7)
		case "panic":
			panic("output check")
		}
	}
}
