package main

import "os"

func main() {
	quit := os.Exit
	defer println("unreachable")
	defer quit(7)
}
