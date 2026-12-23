package main

import (
	"sync/atomic"
	"time"
)

type instant *time.Time
type entry struct{ at time.Time }
type record struct {
	e     entry
	count int
}

func main() {
	first, second := time.Unix(10, 45), time.Unix(11, 12)
	event := record{entry{first}, 1}
	previous := event
	p := &event.e.at
	alias := instant(p)
	var cell atomic.Value
	cell.Store(p)
	keys := map[any]int{p: 1, alias: 2}
	println(alias == p, *alias == first, any(alias) != any(p), keys[cell.Load()], keys[alias])
	event.e.at = second
	println(p == &event.e.at, *p == second, previous.e.at == first)
	event.e = entry{first}
	println(*alias == first, p == cell.Load())
	event = record{entry{second}, 2}
	println(*p == second, keys[&event.e.at], event.count, previous.count)
	*alias = first
	println(event.e.at == first, (*time.Time)(alias) == p, (*time.Time)(p) == p)
	outer := new(event)
	pointed := &outer.e.at
	*outer = record{entry{second}, 3}
	println(pointed == &outer.e.at, *pointed == second, event.e.at == first)
}
