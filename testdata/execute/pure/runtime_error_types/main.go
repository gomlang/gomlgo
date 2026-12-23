package main

import "runtime"

type marker interface{ RuntimeError() }

func again(yield func(int) bool) {
	yield(1)
	yield(2)
}

func examine(name string, operation func()) {
	defer func() {
		value := recover()
		e, isError := value.(error)
		_, isRuntime := value.(runtime.Error)
		_, isNilPanic := value.(*runtime.PanicNilError)
		text, isString := value.(string)
		println(name, isError, isRuntime, isNilPanic, isString)
		if m, ok := value.(marker); ok {
			m.RuntimeError()
		}
		if isError {
			message := e.Error
			println(message())
		} else if isString {
			println(text)
		}
	}()
	operation()
}

func main() {
	examine("range", func() {
		for range again {
			break
		}
	})
	examine("divide", func() { zero := 0; println(1 / zero) })
	examine("map", func() { var values map[int]int; values[1] = 2 })
	examine("shift", func() { n := -1; println(1 << n) })
	examine("call", func() { var f func(); f() })
	examine("pointer", func() { var p *int; panic(p) })
	examine("nil", func() { panic(nil) })
	examine("string", func() { panic("runtime error: user panic") })
}
