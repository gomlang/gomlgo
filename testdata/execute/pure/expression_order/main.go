package main

var n int
var items []int
var target func(int) int

func reset() {
	n = 1
	items = []int{3, 4}
	target = func(x int) int { return x }
}

func change() int {
	n = 5
	items = []int{8, 9, 10}
	target = func(x int) int { return x + 1 }
	return 11
}

func read() int        { return n }
func pair() (int, int) { return n, change() }

func calls() {
	reset()
	println(n + read() + change() + read() + n)
	reset()
	println(n, n < 2, int64(n), min(n, 3), len(items), *new(n), target(change()))
	reset()
	println(pair())
	reset()
	var a, b = n, change()
	println(a, b)
	reset()
	c, d := n, change()
	println(c, d)
	reset()
	defer println(n, change())
	println("saved", n)
}

func literals() {
	reset()
	println([2]int{n, change()}[0])
	reset()
	println([]int{n, change()}[0])
	reset()
	println(struct{ X, Y int }{X: n, Y: change()}.X)
	reset()
	println(map[int]int{n: n, change(): n}[1], n)
	reset()
	println(map[int]int{n: change()}[5], n)
	reset()
	println(map[int][]int{n: {n, change()}}[5][0])
	reset()
	println(len(*(*[3]int)(nil)), len(make([]int, n)), change())
}

func assignments() {
	reset()
	original := items
	items[0] += change()
	println(original[0], items[0])
	reset()
	n += change()
	println(n)
	reset()
	a := [6]int{1, 2, 3, 4, 5, 6}
	a[n], a[read()] = n, change()
	println(a[1], a[5])
	m := map[int]int{0: 2}
	m[0] += func() int {
		m[0] = 9
		return 3
	}()
	println(m[0])
}

func conditions() {
	reset()
	println(n == 1 && change() != 0, n)
	reset()
	println(n == 1 || change() != 0, n)
	reset()
	println(n == 1 && (read() == 1 || change() != 0), change())
	reset()
	println(n, (n > 4 && change() == 11) || read() == 1, n)
}

func channels() {
	current := make(chan int, 3)
	previous := current
	swap := func() int {
		current = make(chan int, 3)
		return 4
	}
	current <- swap()
	println(len(current), len(previous))
	previous = current
	select {
	case current <- swap():
		println(len(current), len(previous))
	default:
		panic("send blocked")
	}
	reset()
	println(n, <-previous, change(), <-previous)
}

func main() {
	calls()
	literals()
	assignments()
	conditions()
	channels()
}
