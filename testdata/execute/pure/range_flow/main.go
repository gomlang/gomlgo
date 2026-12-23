package main

func iter(yield func(int) bool) {
	defer println("iterator done")
	for i := 0; i < 4; i++ {
		if !yield(i) {
			return
		}
	}
}

func run(a int) (out int, text string) {
	defer func() { out += 100; println("outer defer", out) }()
	for i := range iter {
		defer func() { out += i; println("loop defer", i) }()
		out += 10
		if i == a {
			return i, "early"
		}
	}
	return out, "late"
}

func labels(n int) int {
	t := 0
Outer:
	for x := range iter {
		t++
		for y := range iter {
			t += 10
			if x == 0 {
				continue Outer
			}
			if x == 2 {
				break Outer
			}
			if y == 1 {
				continue
			}
			if y == 2 && n == 1 {
				goto End
			}
			if y == 2 && n == 2 {
				return t * 2
			}
		}
	}
	t += 123
End:
	return t
}

func local() {
Outer:
	for i := 0; i < 3; i++ {
		for j := range iter {
			if i == 0 {
				continue Outer
			}
			if i == 2 {
				break Outer
			}
			k := 0
		Again:
			k++
			if k < 2 {
				goto Again
			}
			switch j {
			case 0:
				continue
			case 3:
				break
			default:
				println(i, j, k)
			}
		}
	}
}

func main() {
	println(run(2))
	println(run(5))
	println(labels(0), labels(1), labels(2))
	local()
}
