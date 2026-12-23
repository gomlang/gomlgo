package main

func main() {
	goto done
	_ = make(chan [65536]byte)
	return
done:
}
