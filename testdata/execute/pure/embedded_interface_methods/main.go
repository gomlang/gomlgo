package main

type operation interface{ Apply(int) int }
type add[T ~int] int
type mul int

func (a add[T]) Apply(n int) int { return int(a) + n }
func (m mul) Apply(n int) int    { return int(m) * n }

type group struct{ operation }
type nested struct{ *group }
type wrap[T any] struct {
	x T
	nested
}

func exercise(a operation, n int) {
	f := a.Apply
	g := operation.Apply
	println(a.Apply(n), f(n+1), g(a, n+2))
}
func generic[T operation](a T, n int) {
	f := a.Apply
	g := T.Apply
	println(a.Apply(n), f(n+1), g(a, n+2))
}
func delayed(g *group, a operation) {
	defer func() { println("after", g.Apply(7)) }()
	defer println(a.Apply(8))
	g.operation = mul(5)
}

type catcher interface{ Catch() }
type receiver int

func (receiver) Catch() { println("caught", recover() != nil) }

type catchGroup struct{ catcher }

func call(v catcher) {
	defer func() { println("outer", recover() != nil) }()
	defer v.Catch()
	panic("x")
}
func direct(w catchGroup) {
	defer func() { println("outer", recover() != nil) }()
	defer w.Catch()
	panic("x")
}
func expr(w catchGroup) {
	defer func() { println("outer", recover() != nil) }()
	defer catchGroup.Catch(w)
	panic("x")
}
func catching() { w := catchGroup{receiver(0)}; call(w); call(&w); direct(w); expr(w) }

func main() {
	catching()
	g := group{add[int](7)}
	w := wrap[int]{33, nested{&g}}
	exercise(g, 1)
	exercise(&g, 2)
	exercise(w, 3)
	exercise(&w, 4)
	generic(w, 4)
	generic(&w, 5)
	f := w.Apply
	m := wrap[int].Apply
	p := (*wrap[int]).Apply
	g.operation = mul(3)
	println(w.Apply(4), f(4), m(w, 4), p(&w, 4))
	delayed(&g, &g)
	g.operation = group{group{add[int](9)}}
	exercise(w, 6)
}
