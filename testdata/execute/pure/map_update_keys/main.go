package main

type key int8
type count uint8
type wide uint64

func update(entries map[key]count, k key) count {
	entries[k]++
	return entries[k]
}

func main() {
	keys := [...]key{-128, -1, 0, 1, 127}
	entries := make(map[key]count, len(keys))
	for _, k := range keys {
		entries[k] = 10
	}
	iterations := 0
	sum := 0
	for k, v := range entries {
		if iterations == 0 {
			for _, other := range keys {
				if k != other {
					entries[other] += 5
				}
			}
		}
		iterations++
		sum += int(v)
	}
	println(iterations, sum)
	sum = 0
	for _, k := range keys {
		entries[k] = 255
		sum += int(update(entries, k))
		entries[k]--
		sum += int(entries[k])
	}
	for k := range entries {
		sum += int(k)
	}
	println(len(entries), sum)
	ids := [...]wide{11, 14886173955864302960, 1 << 63, 1<<64 - 1}
	totals := map[wide]int{}
	for i := 0; i < 36; i++ {
		id := ids[i%len(ids)]
		totals[id] += i
	}
	seen := map[wide]int{}
	for k, v := range totals {
		seen[k] = v
	}
	for _, id := range ids {
		println(id, totals[id], seen[id])
	}
	boxed := map[any]int{}
	for _, k := range keys {
		boxed[k]++
		boxed[int8(k)] += 2
		boxed[int(k)] += 3
	}
	println(len(boxed), boxed[key(-1)], boxed[int8(-1)], boxed[-1])
	zero := 0.0
	floats := map[float64]int{zero: 1}
	floats[-zero] = 3
	for k, v := range floats {
		println(1/k < 0, v)
	}
}
