package main

import (
	"runtime"
	"strings"
)

func attempt(label string, op func()) {
	defer func() {
		v := recover()
		s, isText := v.(string)
		n, isInt := v.(int)
		_, isNil := v.(*runtime.PanicNilError)
		err, isRuntime := v.(runtime.Error)
		println(label, isText, s, isInt, n, isNil, isRuntime)
		if isRuntime {
			var e error = err
			println(e.Error())
		}
	}()
	for range strings.Lines("one\ntwo\n") {
		op()
	}
}

func main() {
	attempt("text", func() { panic("callback") })
	attempt("number", func() { panic(42) })
	attempt("nil", func() { panic(nil) })
	attempt("divide", func() { zero := 0; println(1 / zero) })
}
