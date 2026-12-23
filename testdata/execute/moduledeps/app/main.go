package main

import "example.org/provider"

func main() {
	println(provider.Label, provider.Identity(provider.Value).Double(), provider.Events())
}
