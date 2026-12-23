package main

import (
	"context"
	"sync/atomic"
)

func check(ch <-chan struct{}) {
	var cell atomic.Value
	cell.Store(ch)
	loaded := cell.Load()
	m := map[any]int{ch: 1, nil: 3}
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
}
