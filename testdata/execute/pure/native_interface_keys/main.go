package main

import (
	"errors"
	"net/netip"
	"sync/atomic"
	"time"
)

func badKey(mode int) {
	defer func() { println(recover() != nil) }()
	var cell atomic.Value
	var data []int
	if mode < 4 {
		data = []int{3}
	}
	cell.Store(data)
	key := cell.Load()
	m := map[any]int{}
	println(key == nil)
	switch mode % 4 {
	case 0:
		println(key == key)
	case 1:
		m[key] = 1
	case 2:
		println(m[key])
	case 3:
		delete(m, key)
	}
}

func main() {
	var cell atomic.Value
	t := time.Unix(123, 456)
	addr := netip.MustParseAddr("::1")
	all := map[any]int{nil: 1, t: 2, addr: 3, 7: 4, "ok": 5, 1.25: 6, false: 7}
	println(cell.Load() == nil, all[cell.Load()])
	cell.Store(t)
	loaded := cell.Load()
	again, ok := loaded.(time.Time)
	_, wrong := loaded.(int)
	println(loaded == t, t == loaded, loaded == cell.Load(), again == t, ok, wrong, all[loaded])
	delete(all, loaded)
	println(len(all), all[t])

	var addresses, integers, names, floats, flags atomic.Value
	addresses.Store(addr)
	integers.Store(7)
	names.Store("ok")
	floats.Store(1.25)
	flags.Store(false)
	n, present := integers.Load().(int)
	println(addresses.Load() == addr, n, present)
	println(all[addresses.Load()], all[integers.Load()], all[names.Load()], all[floats.Load()], all[flags.Load()])
	all[integers.Load()] = 19
	println(len(all), all[7])

	var failures atomic.Value
	err := errors.New("bad")
	failures.Store(err)
	println(err == any(err), err == failures.Load(), err.Error())
	all[err] = 11
	println(all[failures.Load()])
	for i := 0; i < 8; i++ {
		badKey(i)
	}
}
