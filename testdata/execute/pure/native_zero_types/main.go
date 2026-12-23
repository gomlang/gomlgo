package main

import (
	"net/netip"
	"time"
)

func main() {
	var instant time.Time
	var address netip.Addr
	println(any(instant) != nil, any(time.Time{}) != nil)
	println(any(address) != nil, any(netip.Addr{}) != nil)
}
