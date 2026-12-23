package main

type signed int8

func main() {
	x := signed(120)
	var readers []func() signed
	p := &x
	add := func(v signed) { x += v }
	reset := func(v signed) { x = v }
	val := func() signed { return x }
	for i := 0; i < 5; i++ {
		add(3)
		now := x
		readers = append(readers, func() signed { return now })
		println("next", x, *p, val())
	}
	snapshots := [3]signed{x, *p, val()}
	var saved any = x
	f := func(v signed) { println("defer", v) }
	defer f(x)
	*p = 30
	add(80)
	reset(-12)
	add(-3)
	println("later", *p, val(), saved.(signed), snapshots[0], snapshots[1], snapshots[2])
	for _, r := range readers {
		println("snapshot", r())
	}
	accum := func(start int) func(int) int {
		n := start
		return func(i int) int { n += i; return n }
	}
	left := accum(4)
	right := accum(12)
	println(left(2), right(3), left(-1), right(-4))
}
