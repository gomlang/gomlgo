package main

import "maps"

type count uint8
type delta int16
type sample struct {
	value count
	data  any
}

func capture(v count) func() count {
	return func() count { return v }
}

func mark(m map[string]count, key string) (count, bool) {
	value, ok := m[key]
	return value, ok
}

func deferred(m map[string]count) {
	defer println(m["a"])
	m["a"]++
}

func main() {
	m := map[string]count{"a": 254, "b": 17}
	before := m["a"]
	original, ok := mark(m, "a")
	value := sample{m["a"], m["a"]}
	saved := capture(m["a"])
	clone := maps.Clone(m)
	copied := make(map[string]count)
	maps.Copy(copied, m)
	m["a"]++
	deferred(m)
	println(before, original, ok, value.value, value.data.(count), saved())
	println(m["a"], clone["a"], copied["a"])
	clone["a"] = 4
	copied["a"]++
	println(m["a"], clone["a"], copied["a"])
	vals := map[int]delta{}
	for i := 0; i < 32; i++ {
		vals[i] = delta(i - 16)
	}
	var captures [32]func() delta
	sum := 0
	for k, v := range vals {
		captures[k] = func() delta { return v }
		vals[k] += 30
		sum += int(v)
	}
	after := 0
	prior := 0
	for i := 0; i < 32; i++ {
		after += int(vals[i])
		prior += int(captures[i]())
	}
	println(sum, prior, after)
	delete(vals, 7)
	vals[42] = -32768
	vals[42]--
	println(vals[42], captures[7]())
	clear(vals)
	println(len(vals), captures[26]())
	large := map[any]uint64{}
	high := uint64(1 << 63)
	for i := 0; i < 9; i++ {
		large[count(i)] = high + uint64(i)
	}
	old := large[count(3)]
	large[count(3)]++
	_, missing := large[3]
	println(old, large[count(3)], missing)
}
