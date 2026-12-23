package main

import (
	"bytes"
	"sync/atomic"
	"time"
)

func main() {
	var count *int
	var stamp *time.Time
	var elapsed *time.Duration
	var buffer *bytes.Buffer
	table := map[any]int{nil: 1, count: 2, stamp: 3, elapsed: 4, buffer: 5}
	var numbers, times, durations, buffers atomic.Value
	numbers.Store(count)
	times.Store(stamp)
	durations.Store(elapsed)
	buffers.Store(buffer)
	println(len(table), table[nil], table[numbers.Load()], table[times.Load()], table[durations.Load()], table[buffers.Load()])
	n, ok := numbers.Load().(*int)
	t, good := times.Load().(*time.Time)
	_, wrong := times.Load().(*int)
	println(n == nil, ok, t == nil, good, wrong)
	println(numbers.Load() != nil, times.Load() == stamp, elapsed == durations.Load(), buffers.Load() == buffer)
	delete(table, durations.Load())
	println(len(table), table[elapsed])
	b := bytes.NewBufferString("test")
	other := bytes.NewBufferString("test")
	table[b] = 8
	buffers.Store(b)
	loaded := buffers.Load()
	same, ok := loaded.(*bytes.Buffer)
	println(same == b, ok, loaded == b, loaded != other, table[loaded])
}
