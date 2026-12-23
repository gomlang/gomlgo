package main

func main() {
	switch 1 {
	case 0:
		_ = make(chan [65536]byte)
	case 1:
		fallthrough
	case 2:
	}
}
