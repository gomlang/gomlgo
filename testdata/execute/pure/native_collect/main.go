package main

import (
	"iter"
	"slices"
	"sync"
	"time"
)

func items(y func(int) bool) {
	if y(2) {
		y(1)
	}
}

type code int
type detail struct{ X int }

func trapped(f func()) (v any) {
	defer func() { v = recover() }()
	f()
	return nil
}

func throughPull(v any) any {
	return trapped(func() {
		next, stop := iter.Pull(func(y func(int) bool) {
			if y(3) {
				panic(v)
			}
		})
		defer stop()
		next()
		next()
	})
}

func panics() {
	p := &detail{X: 11}
	once := sync.OnceFunc(func() { panic(p) })
	first := trapped(once)
	n := throughPull(code(7)).(code)
	items := throughPull([]int{8, 9}).([]int)
	value := throughPull(detail{X: 10}).(detail)
	ptr := throughPull(p).(*detail)
	f := throughPull(func() int { return 13 }).(func() int)
	stamp := throughPull(time.Unix(88, 42)).(time.Time)
	second := trapped(once)
	println(n, items[1], value.X, ptr == p, first == p, first == second, f(), stamp.Unix(), stamp.Nanosecond())
	snapshot := trapped(func() {
		_ = slices.SortedFunc(slices.Values([]int{4, 1}), func(x, y int) int { panic(map[string]int{"sum": x + y}) })
	})
	println(snapshot.(map[string]int)["sum"])
}

func nested() {
	ended := 0
	pipeline := func(y func(int) bool) {
		defer func() { ended++ }()
		next, stop := iter.Pull[int](items)
		defer stop()
		for {
			v, ok := next()
			if !ok || !y(v*2) {
				return
			}
		}
	}
	next, stop := iter.Pull(pipeline)
	defer stop()
	ch := make(chan int)
	go func() { v, _ := next(); ch <- v }()
	first := <-ch
	stop()
	_, more := next()
	println(first, more, ended)
}

func main() {
	panics()
	nested()
	var seq iter.Seq[int] = items
	got := slices.Collect(seq)
	sorted := slices.Sorted(seq)
	println(len(got), got[0], sorted[0])
	next, stop := iter.Pull(seq)
	defer stop()
	v, ok := next()
	println(v, ok)
	stop()
	v, ok = next()
	println(v, ok)
	nextPair, stopPair := iter.Pull2(slices.All(got))
	defer stopPair()
	for {
		k, v, ok := nextPair()
		println(k, v, ok)
		if !ok {
			break
		}
	}
}
