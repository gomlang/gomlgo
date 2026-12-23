package main

func sequence(yield func(int) bool) {
	if !yield(7) {
		panic("finalize")
	}
}
func hidden() int {
	defer func() { println("hidden", recover() != nil) }()
	for n := range sequence {
		return n + 1
	}
	return -1
}
func named() (n int) {
	defer func() { println("named", recover() != nil) }()
	for i := range sequence {
		n = i
		return
	}
	return -1
}
func scope() (n int) {
	defer func() { println("scope", recover() != nil) }()
	for n := range sequence {
		return n * 2
	}
	return -1
}
func deferred() (out int) {
	set := func(v int) { out = v }
	defer func() { println("deferred", recover() != nil) }()
	for i := range sequence {
		defer set(i)
		return i + 1
	}
	return -1
}
func pair() (int, string) { return 3, "pair" }
func multi() (int, string) {
	defer func() { println("multi", recover() != nil) }()
	for range sequence {
		return pair()
	}
	return -1, "error"
}
func nested() (v int) {
	defer func() { println("nested", recover() != nil) }()
	for i := range sequence {
		for j := range sequence {
			return i * j
		}
	}
	return -1
}
func main() {
	println(hidden())
	println(named())
	println(scope())
	println(deferred())
	println(multi())
	println(nested())
}
