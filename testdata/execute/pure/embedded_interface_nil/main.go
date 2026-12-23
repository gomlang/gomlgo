package main

type operation interface{ Apply(int) }
type counter int

func (c counter) Apply(n int) { println(int(c) + n) }

type group struct{ operation }
type nested struct{ *group }

func report() {
	if p := recover(); p != nil {
		println(p.(error).Error())
	}
}
func called(a operation) { defer report(); a.Apply(3) }
func bound(w nested)     { defer report(); f := w.Apply; println("bound"); f(4) }
func via(a operation)    { defer report(); f := a.Apply; println("via"); f(5) }
func expr(w nested)      { defer report(); f := nested.Apply; println("expr"); f(w, 6) }
func deferred(w *group, a operation) {
	defer report()
	defer a.Apply(7)
	defer (*group).Apply(w, 8)
	defer w.Apply(9)
	w.operation = counter(22)
}
func direct(w *group) { defer report(); defer w.Apply(10); println("registered") }
func main() {
	called(nested{})
	called(group{})
	bound(nested{})
	bound(nested{&group{}})
	via(nested{})
	expr(nested{})
	expr(nested{&group{}})
	w := &group{counter(3)}
	deferred(w, w)
	direct(&group{})
}
