package main

import (
	"net/netip"
	"time"
)

func main() {
	var instant time.Time
	var address netip.Addr
	times := map[time.Time]int{instant: 3}
	addresses := map[netip.Addr]int{address: 7}
	println(instant == time.Time{}, times[time.Time{}])
	println(address == netip.Addr{}, addresses[netip.Addr{}])
}
