package main

func twice(yield func() bool) {
	yield()
	yield()
}
func main() {
	for range twice {
		break
	}
}
