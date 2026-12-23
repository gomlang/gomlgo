package main

import (
	"bytes"
	"runtime"
	"sync/atomic"
)

type numbers []int
type entry struct{ Key any }
type invalid struct{ Field []int }

func report() {
	err, ok := recover().(runtime.Error)
	if ok {
		println(err.Error())
	} else {
		println("missing runtime.Error")
	}
}

func compare(key any) {
	defer report()
	println(key == key)
}

func check(key any, mode int) {
	defer report()
	m := map[any]int{}
	if mode >= 6 {
		m = nil
	} else if mode >= 3 {
		m["seed"] = 1
	}
	switch mode % 3 {
	case 0:
		m[key] = 3
	case 1:
		println(m[key])
	case 2:
		delete(m, key)
	}
}

func main() {
	check([]int(nil), 0)
	check([]byte{1}, 1)
	check(map[string]bool{}, 2)
	check((func())(nil), 0)
	check(numbers{}, 1)
	check(invalid{}, 2)
	check(entry{Key: []string{"key"}}, 0)
	check([2]any{1, []int{}}, 1)
	check(bytes.Buffer{}, 2)
	var cell atomic.Value
	cell.Store([]int{3})
	check(cell.Load(), 0)
	compare(cell.Load())
	compare(bytes.Buffer{})
	cell.Store([]int(nil))
	compare(cell.Load())
	check(cell.Load(), 1)
	check(cell.Load(), 5)
	check([]int{}, 4)
	check([]int{}, 5)
	check([]int{}, 7)
	check([]int{}, 8)
	check([]int{}, 6)
}
