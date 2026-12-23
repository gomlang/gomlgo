package main

type code uint16

type operation interface {
	print(int)
}

type number int

func (n number) print(v int) {
	println(n, v)
}

func produce(yield func(int) bool) {
	for i := 0; i < 3; i++ {
		if !yield(i) {
			return
		}
	}
}

func run(call func(int), receiver operation) {
	defer func() {
		v, ok := recover().(code)
		println("panic", v, ok)
	}()
	v := code(77)
	defer panic(v)
	v++
	defer receiver.print(int(v))
	for n := range produce {
		defer call(n)
		call(n + 10)
	}
	receiver.print(90)
	call(99)
}

func main() {
	run(func(v int) { println("call", v) }, number(42))
}
