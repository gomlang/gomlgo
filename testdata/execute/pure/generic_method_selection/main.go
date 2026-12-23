package main

type action interface{ Apply(int) int }
type Score[T ~int] struct{ v T }

func (c Score[T]) Apply(n int) int { return int(c.v) + n }

func (c *Score[T]) Inc() { c.v++ }

type Plain int

func (p Plain) Apply(n int) int { return int(p) + n }

type Box[T ~int] struct{ Score[T] }
type Wrap struct{ *Score[int] }

func test[T action](v T) {
	f := v.Apply
	e := T.Apply
	println(v.Apply(9), f(7), e(v, 5))
}

func call[T ~int](v Score[T]) {
	e := Score[T].Apply
	f := v.Apply
	println(v.Apply(9), e(v, 7), f(5))
}

func via[T ~int](b Box[T]) {
	e := Box[T].Apply
	f := b.Apply
	b.Inc()
	println(b.Apply(3), f(4), e(b, 5))
}

func main() {
	c := Score[int]{v: 10}
	test(c)
	test(&c)
	test(Plain(3))
	test(Wrap{&c})
	call(c)
	via(Box[int]{c})
}
