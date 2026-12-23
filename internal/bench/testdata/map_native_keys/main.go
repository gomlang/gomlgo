package main

import (
	"net/netip"
	"time"
)

func main() {
	data := map[any]int{time.Unix(1234, 567): 3, netip.MustParseAddr("::1"): 5}
	stamp := any(time.Unix(1234, 567))
	addr := any(netip.MustParseAddr("::1"))
	total := 0
	for i := 0; i < 20000; i++ {
		total += data[stamp] + data[addr]
	}
	println(total)
}
