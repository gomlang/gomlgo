package main

func main() {
	defer func() { println(recover() != nil) }()
	var m map[int]int
	for i := 0; i < 2; i++ {
		m[i]++
	}
}
