package main

type key int8

func deferred(m map[key]int) {
	k := key(-3)
	defer delete(m, k)
	k++
	delete(m, k)
}

func argument(list *[]int, n int) key {
	*list = append(*list, n)
	return key(n)
}

func target(list *[]int, m map[key]int) map[key]int {
	*list = append(*list, 7)
	return m
}

func invalid(m map[any]int) {
	defer func() {
		v := recover()
		if e, ok := v.(error); ok {
			println(e.Error())
		} else {
			println(v.(string))
		}
	}()
	delete(m, []int{1})
}

func main() {
	entries := map[key]int{}
	for i := -128; i < 128; i++ {
		entries[key(i)] = i + 128
	}
	for i := -128; i < 128; i++ {
		if i%4 == 0 {
			delete(entries, key(i))
			delete(entries, key(i))
		}
	}
	var events []int
	delete(target(&events, entries), argument(&events, -127))
	println(events[0], events[1], len(entries), entries[-127], entries[127])
	deferred(entries)
	println(len(entries), entries[-3], entries[-2], entries[-1])
	invalid(nil)
	invalid(map[any]int{})
	invalid(map[any]int{1: 2})
}
