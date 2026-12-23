package main

import (
	"os"
	"sync/atomic"
	"time"
)

func main() {
	var duration, month, mode atomic.Value
	duration.Store(time.Second)
	month.Store(time.January)
	mode.Store(os.FileMode(0755))
	a := duration.Load()
	b := month.Load()
	c := mode.Load()
	println(a == time.Second, a == int64(time.Second), b == time.January, c == os.FileMode(0755))
	d, ok := a.(time.Duration)
	println(d == time.Second, ok)
	m := map[any]int{time.Second: 1, int64(time.Second): 2, time.January: 3, os.FileMode(0755): 4}
	println(m[a], m[b], m[c])
}
