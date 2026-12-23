package main

import (
	"example.org/provider"
	"example.org/shared"
)

func main() {
	println(provider.Label, provider.Identity(shared.Number(21)).Double(), shared.Events)
}
