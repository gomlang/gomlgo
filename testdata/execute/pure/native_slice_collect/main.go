package main

import (
	"slices"
	"strings"
)

func main() {
	values := slices.Collect(strings.SplitSeq("abc|de", "|"))
	values = slices.AppendSeq(values, strings.FieldsSeq("f gh"))
	println(len(values), values[0], values[1], values[2], values[3])
	for chunk := range slices.Chunk(values, 3) {
		println(len(chunk), cap(chunk), chunk[0])
	}
}
