package main

type zero struct {
	Q [0]string
	B struct{}
}

func attempt(f func() int) {
	defer func() {
		if e := recover(); e != nil {
			if err, ok := e.(error); ok {
				println("error", err.Error())
			} else {
				println("other")
			}
		}
	}()
	println("ok", f())
}
func large(n int, huge uint64) {
	attempt(func() int { return len(make([]int, n)) })
	attempt(func() int { return len(make([]string, n)) })
	attempt(func() int { return len(make([]struct{ X, Y int }, n)) })
	attempt(func() int { return len(make([]uint16, 1, n)) })
	attempt(func() int { return len(make([][2]int, n)) })
	attempt(func() int { return len(make([]byte, n)) })
	attempt(func() int { return len(make([]int, 1, n)) })
	attempt(func() int { return len(make([]int, n, n)) })
	attempt(func() int { return len(make([]int, huge)) })
	attempt(func() int { return len(make([]string, 1, huge)) })
	attempt(func() int { return len(make([]zero, huge)) })
}
func main() {
	n := int(^uint(0) >> 1)
	large(n, ^uint64(0))
	z := make([]zero, n, n)
	println(len(z), cap(z), z == nil)
	println(copy(z[:n-1], z[1:]))
	clear(z)
	z[n-1] = zero{}
	println(z[n-1] == z[0])
	println(&z[0] == &z[n-1])
	a := z[n-2 : n]
	p := (*[2]zero)(a)
	*p = [2]zero{}
	println(p[1] == z[0])
	attempt(func() int { return len(append(z, zero{})) })
	z = append(z[:0:0], zero{}, zero{}, zero{})
	println(len(z), cap(z))
}
