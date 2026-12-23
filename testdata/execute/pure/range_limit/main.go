package main

func forever(yield func() bool) {
	for yield() {
	}
}
func main() {
	for range forever {
	}
}
