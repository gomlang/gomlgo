package main

import (
	"io/fs"
	"math"
	"strings"
)

func main() {
	absolute := math.Abs
	regular := fs.FileMode(0).IsRegular
	check := (*fs.FileMode).IsRegular
	mode := fs.ModeDir
	println(int(absolute(-4.5)), regular(), check(&mode))
	cut := strings.Cut
	before, after, found := cut("one.two", ".")
	println(before, after, found)
	repeat := strings.Repeat
	defer func() { println(recover().(string)) }()
	defer repeat("invalid", -1)
}
