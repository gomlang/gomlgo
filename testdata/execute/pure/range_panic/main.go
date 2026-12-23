package main

func again(y func(int) bool) {
	y(1)
	y(2)
}

func swallow(y func(int) bool) {
	defer func() { println("swallowed", recover().(string)) }()
	y(1)
}

func retry(y func(int) bool) {
	defer func() { println("retry", recover().(string)); y(2) }()
	y(1)
}

func direct(y func(int) bool) {
	defer println("direct iterator done")
	y(1)
}

func bad(name string, seq func(func(int) bool), stop bool) {
	defer func() { println(name, recover() != nil) }()
	for x := range seq {
		defer println("body", x)
		if stop {
			break
		}
		panic("body panic")
	}
}

func late() {
	defer func() { println("late", recover() != nil) }()
	var saved func(int) bool
	for x := range func(y func(int) bool) { saved = y; y(1) } {
		println("first", x)
	}
	saved(2)
}

func reused() {
	var saved []func(int) bool
	for i := 0; i < 3; i++ {
		for x := range func(y func(int) bool) { saved = append(saved, y); y(i) } {
			println("current", x)
			if i > 0 {
				func() {
					defer func() { println("previous", recover() != nil) }()
					saved[i-1](999)
				}()
			}
		}
	}
}

func early() (s string) {
	defer func() { s += ":outer" }()
	for x := range direct {
		defer func() { println("body recovered", recover().(string)); s = "body" }()
		println("x", x)
		panic("panic")
	}
	return "bad"
}

func main() {
	bad("twice", again, true)
	bad("swallow", swallow, false)
	bad("retry", retry, false)
	bad("direct", direct, false)
	late()
	reused()
	println(early())
}
