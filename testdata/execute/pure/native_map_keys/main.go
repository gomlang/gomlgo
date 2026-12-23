package main

import (
	"errors"
	"net/netip"
	"time"
)

type event struct {
	stamp time.Time
	addr  netip.Addr
}

func main() {
	a := time.Unix(1234, 567)
	b := time.Unix(1234, 567)
	var zero time.Time
	times := map[time.Time]int{a: 1, zero: 2}
	times[b] = 3
	println(a == b, a != zero, len(times), times[a], times[time.Time{}])
	delete(times, b)
	println(len(times), times[a])

	host := netip.MustParseAddr("fe80::1%eth0")
	copyHost := netip.MustParseAddr("fe80::1%eth0")
	other := netip.MustParseAddr("fe80::1%eth1")
	addrs := map[netip.Addr]int{host: 1, other: 2}
	println(host == copyHost, host != other, len(addrs), addrs[copyHost], addrs[other])
	events := map[event]int{{a, host}: 9}
	println(events[event{b, copyHost}], events[event{a, other}])

	first := errors.New("same")
	second := errors.New("same")
	e := first
	failures := map[error]int{first: 1, second: 2, nil: 3}
	println(first == e, first == second, len(failures), failures[e], failures[second], failures[nil])

	duration, err := time.ParseDuration("2s")
	durations := map[time.Duration]int{time.Second: 1, duration: 2}
	println(err == nil, duration == 2*time.Second, durations[time.Second], durations[2*time.Second])
	keys := map[any]int{a: 1, host: 2, first: 3, duration: 4, int64(duration): 5}
	println(any(a) == any(b), any(a) == any(host), any(first) == any(e))
	println(a == any(b), any(host) == copyHost, duration == any(2*time.Second), int64(duration) != any(duration))
	println(len(keys), keys[b], keys[copyHost], keys[e], keys[2*time.Second], keys[int64(duration)])
	delete(keys, b)
	delete(keys, copyHost)
	println(len(keys), keys[a], keys[host])
}
