package main

type counter int

type adder interface{ add(counter) counter }

func (c counter) add(v counter) counter { return c + v }

func arithmetic(a adder) {
	bound := counter(5).add
	expression := counter.add
	println(a.add(7), bound(3), expression(2, 6))
}

func (c counter) show(v int) { println("method", c, v) }

func add(a, b int) int { return a + b }

func order(n int) (total int) {
	defer add(n, 1)
	defer counter(n).show(n)
	defer func() { total++ }()
	appendDigit := func(v int) int {
		total = total*10 + v
		return total * 2
	}
	defer appendDigit(n)
	n++
	defer appendDigit(n)
	n++
	defer func() { total = total*10 + n }()
	total = 1
	return
}

func recovered(x int8) (n int8) {
	defer func() { n = n*3 + 7 }()
	defer func() { println("caught", recover().(int), n) }()
	defer func(i int8) { n = n*3 + i }(x)
	defer func(i int8) { n = n*3 + i }(x + 1)
	defer func() { n = n*3 + x }()
	x = 22
	n = 3
	panic(17)
}

func numbers(yield func(int) bool) {
	for i := 1; i <= 5; i++ {
		if !yield(i) {
			return
		}
	}
}

func iteration() (total int) {
	for n := range numbers {
		defer func() { total = total*10 + n }()
		if n == 3 {
			break
		}
	}
	return 9
}

func paired() (a, b uint16) {
	shift := func(n uint16) { a, b = b+n, a*3 }
	defer shift(4)
	defer shift(3)
	return 50000, 60000
}

func main() {
	println(order(3))
	println(recovered(4))
	println(iteration())
	println(paired())
	arithmetic(counter(4))
}
