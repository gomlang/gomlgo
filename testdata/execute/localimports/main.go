package main

import (
	"example.com/localimports/a"
	_ "example.com/localimports/b"
	"example.com/localimports/shared"
	"example.com/localimports/values"
	"fmt"
)

var Initial = a.Identity(a.Number(values.Answer))

func init() { shared.Record("main;") }
func main() {
	fmt.Println(shared.Events, shared.Count)
	fmt.Println(Initial.Double(), a.Upper("ok"), a.Value, a.Seed)
	shared.Count += 10
	fmt.Println(shared.Count)
}
