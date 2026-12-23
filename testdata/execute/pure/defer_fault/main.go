package main

type action interface{ apply(int) }

type item struct{}

func (p *item) apply(n int) { println("typed nil", p == nil, n) }

func arg(n int) int {
	println("arg", n)
	return n
}

func report() {
	if p := recover(); p != nil {
		println("caught", p.(error).Error())
	} else {
		println("normal")
	}
}

func nilFunction() {
	defer report()
	var f func(int)
	defer f(arg(1))
	println("registered")
}

func nested() {
	defer report()
	defer func() { println("another") }()
	var f func()
	defer f()
	panic(88)
}

func nilInterface() {
	defer report()
	var a action
	defer a.apply(arg(2))
	println("unexpected")
}

func nilExpression() {
	defer report()
	var a action
	defer action.apply(a, arg(3))
	println("expression registered")
}

func nilValue() {
	defer report()
	var a action
	f := a.apply
	f(arg(4))
}

func direct() {
	defer report()
	var a action
	a.apply(arg(5))
}

func typedNil() {
	defer report()
	var a action = (*item)(nil)
	defer a.apply(arg(6))
}

func deferredDelete() {
	defer report()
	m := map[any]int{33: 33}
	defer delete(m, []int{4})
	println("delete registered")
}

func main() {
	defer deferredDelete()
	defer typedNil()
	defer direct()
	defer nilValue()
	defer nilExpression()
	defer nilInterface()
	defer nested()
	defer nilFunction()
}
