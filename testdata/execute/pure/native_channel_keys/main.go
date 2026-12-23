package main

import (
	"context"
	"sync/atomic"
	"time"
)

func check(ch <-chan struct{}) {
	var cell atomic.Value
	cell.Store(ch)
	loaded := cell.Load()
	m := map[any]int{ch: 1, nil: 3}
	var zero <-chan struct{}
	value, ok := loaded.(<-chan struct{})
	_, both := loaded.(chan struct{})
	_, other := loaded.(<-chan int)
	println(value == ch, ok, both, other, loaded == zero, m[zero])
	println(ch == nil, loaded == nil, loaded == ch, m[loaded], m[nil])
	m[loaded] = 2
	println(len(m), m[ch], m[loaded], m[nil])
	delete(m, loaded)
	println(len(m), m[ch], m[nil])
	m[loaded] = 4
	println(len(m), m[ch], m[nil])
	delete(m, ch)
	println(len(m), m[loaded], m[nil])
}

func main() {
	check(context.Background().Done())
	ctx, cancel := context.WithCancel(context.Background())
	check(ctx.Done())
	cancel()
	check(ctx.Done())
	ch := time.After(0)
	var cell atomic.Value
	cell.Store(ch)
	loaded := cell.Load()
	value, ok := loaded.(<-chan time.Time)
	_, both := loaded.(chan time.Time)
	m := map[any]int{ch: 3}
	println(value == ch, ok, both, loaded == ch, m[loaded])
}
