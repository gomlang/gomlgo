package main

import "runtime"

type printer interface{ Print(int) }

type item struct{ value int }
type generic[T any] struct{ value T }
type group struct{ *item }
type nested struct{ *group }
type pointer int

func (i item) Print(n int)       { println("item", i.value, n) }
func (i generic[T]) Print(n int) { println("generic", i.value, n) }
func (p *pointer) Print(n int)   { println("pointer", p == nil, n) }

func report() {
	if x := recover(); x != nil {
		e, ok := x.(runtime.Error)
		println(ok, e.Error())
	}
}

func arg(n int) int {
	println("arg", n)
	return n
}

func invoke(p printer)   { defer report(); p.Print(arg(1)) }
func deferred(p printer) { defer report(); defer p.Print(arg(2)); println("registered") }
func bound(p printer)    { defer report(); f := p.Print; f(arg(3)) }
func expr()              { defer report(); f := (*item).Print; f(nil, arg(4)) }
func deferredExpr()      { defer report(); defer (*item).Print(nil, arg(5)); println("registered") }
func direct()            { defer report(); var p *item; p.Print(arg(6)) }
func nilValue()          { defer report(); var p *item; f := p.Print; f(arg(7)) }

func main() {
	invoke((*item)(nil))
	invoke((*generic[int])(nil))
	invoke((*group)(nil))
	invoke(group{})
	invoke(&group{})
	invoke(nested{})
	invoke(nested{&group{}})
	invoke(&item{1})
	invoke((*pointer)(nil))
	deferred((*item)(nil))
	bound((*item)(nil))
	expr()
	deferredExpr()
	direct()
	nilValue()
}
