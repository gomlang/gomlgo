package main

import (
	"io/fs"
	"math"
)

func main() {
	abs := math.Abs
	regular := fs.FileMode(0).IsRegular
	n := 0
	for i := 0; i < 5000; i++ {
		if regular() {
			n += int(abs(float64(-i)))
		}
	}
	println(n)
}
