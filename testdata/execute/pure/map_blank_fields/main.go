package main

type key struct {
	X int
	_ int
}

type hidden struct {
	_  any
	ID int
}

type invalid struct {
	_ []int
}

var calls int

func effect() int {
	calls++
	return calls
}

func badKey() {
	defer func() { println(recover() != nil) }()
	m := map[any]int{}
	m[invalid{}] = 1
}

func main() {
	a := key{1, effect()}
	b := key{1, effect()}
	m := map[key]int{a: 7}
	println(calls, a == b, m[b], m[a])
	h := hidden{[]int{1}, 1}
	z := hidden{nil, 1}
	m2 := map[hidden]int{h: 9}
	println(h == z, m2[z])
	badKey()
}
