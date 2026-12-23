package main

import (
	"sync/atomic"
	"time"
)

type stamp = time.Time

func address(t time.Time) *time.Time        { return &t }
func replace(t *time.Time, value time.Time) { *t = value }

func main() {
	first := time.Unix(10, 1)
	second := time.Unix(20, 2)
	current := first
	copied := current
	boxedCopy := any(current)
	var snapshots atomic.Value
	snapshots.Store(current)
	p := &current
	q := &copied
	var cell atomic.Value
	cell.Store(p)
	keys := map[any]int{p: 1, q: 2}
	direct := map[*time.Time]int{p: 3, q: 4}
	current = second
	fromCell, ok := cell.Load().(*time.Time)
	println(p == &current, q != p, cell.Load() == p, fromCell == p, ok)
	println(keys[cell.Load()], keys[&current], keys[&copied], direct[&current], direct[fromCell])
	println(*p == second, *fromCell == second, copied == first, *q == first, first != second)
	println(boxedCopy == first, snapshots.Load() == first)
	current, copied = copied, current
	println(*p == first, *q == second, first != second)
	snapshot := *p
	replace(p, second)
	println(current == second, copied == second, snapshot == first)
	*q = first
	println(current == second, *q == first)
	var alias stamp
	aliasAddress := &alias
	alias = first
	println(aliasAddress == &alias, *aliasAddress == first)
	allocated, cloned := new(time.Time), new(first)
	*allocated = second
	cell.Store(allocated)
	println(allocated == cell.Load(), *allocated == second, *cloned == first, cloned != allocated)
	*cloned = second
	println(first != *cloned)
	escaped := address(first)
	stored := map[*time.Time]int{escaped: 1}
	for i := 0; i < 40; i++ {
		v := address(first)
		*v = second
		stored[v] = i + 2
	}
	println(len(stored), stored[escaped], *escaped == first, first != second)
}
