package main

type record struct {
	pair [2]int
	keys []int
}

func main() {
	items := make([]record, 2, 4)
	items[0] = record{[2]int{3, 4}, []int{5, 6}}
	items[1] = items[0]
	saved := items[0]
	pointer := &items[0].pair[1]
	view := items[:1]
	view[0].pair[0] = 11
	*pointer = 12
	view[0].keys[1] = 13
	println(items[0].pair[0], items[0].pair[1], items[1].pair[0], saved.pair[1], saved.keys[1])
	items = append(items, items...)
	items[2].pair[0] = 14
	items[2].keys[0] = 15
	println(items[0].pair[0], items[2].pair[0], items[0].keys[0])
	grown := append(items, items[0])
	*pointer = 29
	println(items[0].pair[1], grown[0].pair[1], grown[4].pair[1])
	s := []int{1, 2, 3, 4, 5, 6}
	n := copy(s[1:], s[:4])
	m := copy(s, s[2:])
	println(n, m, s[0], s[1], s[2], s[3], s[4], s[5])
	s = append(s[:2], s[1:5]...)
	println(s[0], s[1], s[2], s[3], s[4], s[5])
	clear(s[1:5])
	println(s[0], s[1], s[4], s[5])
	array := [3]int{1, 2, 3}
	snapshot := array
	alias := array[:]
	copy(alias[1:], alias)
	array[0] = 42
	println(alias[0], array[1], array[2], snapshot[0], snapshot[1], snapshot[2])
}
