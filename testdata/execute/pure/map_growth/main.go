package main

func main() {
	negative := -1
	huge := uint64(1) << 63
	a := make(map[int]int, negative)
	b := make(map[int]int, huge)
	println(len(a), len(b))
	m := make(map[int64]int, 32)
	for i := 0; i < 200; i++ {
		m[int64(i)<<32] = i
	}
	for i := 0; i < 200; i += 3 {
		delete(m, int64(i)<<32)
	}
	for i := 200; i < 800; i++ {
		m[int64(i)<<32] = i
	}
	sum, count := 0, 0
	for i := 0; i < 800; i++ {
		v, ok := m[int64(i)<<32]
		if ok {
			count++
			sum += v
		}
	}
	println(count, len(m), sum)
	for k := range m {
		delete(m, k)
	}
	println(len(m))
}
