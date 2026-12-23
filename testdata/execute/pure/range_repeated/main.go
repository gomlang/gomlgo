package main

var saved func(int) bool

func invoke(f func()) {
	defer func() {
		if r := recover(); r != nil {
			switch e := r.(type) {
			case error:
				println(e.Error())
			case string:
				println(e)
			default:
				panic("unexpected recovered type")
			}
		}
	}()
	f()
}

func trigger() {
	invoke(func() { println("yield", saved(16)) })
}

func seq(yield func(int) bool) {
	saved = yield
	yield(1)
	trigger()
	trigger()
}

func after(yield func(int) bool) {
	saved = yield
	yield(2)
}

func early(yield func(int) bool) {
	saved = yield
	panic("before")
}

func late(yield func(int) bool) {
	saved = yield
	yield(3)
	panic("after")
}

func main() {
	invoke(func() {
		for v := range seq {
			println("break", v)
			break
		}
	})
	trigger()
	trigger()
	invoke(func() {
		for v := range after {
			println("done", v)
		}
	})
	trigger()
	trigger()
	invoke(func() {
		for v := range early {
			println("early", v)
		}
	})
	trigger()
	trigger()
	invoke(func() {
		for v := range late {
			println("late", v)
			break
		}
	})
	trigger()
	trigger()
}
