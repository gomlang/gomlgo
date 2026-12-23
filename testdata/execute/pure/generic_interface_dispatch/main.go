package main

type operation interface{ Apply(int) int }
type resetter interface{ Reset(int) }

type counter[T ~int | ~int16 | ~int64] struct{ value T }

func (c counter[T]) Apply(n int) int { return int(c.value) + n }
func (c *counter[T]) Reset(n int)    { c.value = T(n) }

type alias = counter[int16]
type group struct{ counter[int64] }
type pointerGroup struct{ *counter[int16] }

type pair[A, B any] struct {
	first  A
	second B
}

func (p pair[A, B]) Get() (B, A) { return p.second, p.first }

type getter[A, B any] interface{ Get() (B, A) }

func read[A, B any](g getter[A, B]) { println(g.Get()) }

func use(c operation, n int) int {
	f := c.Apply
	g := operation.Apply
	return c.Apply(n) + f(n+1) + g(c, n+2)
}

func deferred(c operation, r resetter, n int) {
	defer func() { println(c.Apply(n)) }()
	defer r.Reset(n)
	defer resetter.Reset(r, n+1)
}

func save(c any) operation { return c.(operation) }

func makeCounter[T ~int | ~int16 | ~int64](v T) operation {
	return counter[T]{value: v}
}

func main() {
	var c operation = counter[int]{value: 5}
	println(use(c, 9))
	x := alias{value: 6}
	y := operation(x)
	println(use(y, 10))
	var r resetter = &x
	r.Reset(11)
	println(use(&x, 12), use(x, 10))
	println(use(save(counter[int64]{value: 14}), 13))
	println(use(group{counter[int64]{3}}, 15))
	println(use(pointerGroup{&x}, 16))
	println(use(makeCounter(int16(19)), 17))
	deferred(&x, r, 21)
	deferred(y, r, 22)
	read[int, string](pair[int, string]{3, "foo"})
	read[string, int](pair[string, int]{"bar", 5})
}
