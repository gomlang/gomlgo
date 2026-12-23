package main

type binary func(int, int) int

func add(x, y int) int {
	return x + y
}

type counter int

func (c counter) next(x int) int {
	return int(c) + x
}

func attempt(f func()) {
	defer func() {
		if v := recover(); v != nil {
			_, ok := v.(error)
			println("caught", ok)
		}
	}()
	f()
}

func (c counter) report(label string, values ...int) {
	sum := int(c)
	for _, value := range values {
		sum += value
	}
	println(label, sum)
}

func boundArguments() {
	current := counter(5)
	report := current.report
	defer report("deferred", 9)
	current = 12
	report("several", 1, 2)
	current.report("current")
	report("empty")
	report("slice", []int{3, 4}...)
}

func main() {
	boundArguments()
	var sum binary = add
	println("sum", sum(2, 3))
	zero := func() int { return 0 }
	println("zero", zero())
	n := 1
	advance := func(x int) (int, int) {
		old := n
		n += x
		return old, n
	}
	a, b := advance(2)
	c, d := advance(4)
	println("state", a, b, c, d)
	bound := counter(10).next
	expression := counter.next
	println("methods", bound(5), expression(6, 9))
	divide := func(x, y int) int { return x / y }
	attempt(func() { println(divide(3, 0)) })
	var nothing func()
	attempt(func() { nothing() })
	attempt(func() {
		defer func() { println("deferred", n) }()
		panic("stop")
	})
	var factorial func(int) int
	factorial = func(n int) int {
		if n == 0 {
			return 1
		}
		return n * factorial(n-1)
	}
	println("closure", factorial(5))
}
