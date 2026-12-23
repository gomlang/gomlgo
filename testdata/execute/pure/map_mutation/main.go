package main

func nested(m map[int]int, depth int) int {
	if depth == 0 {
		return 1
	}
	total := 0
	for range m {
		total += nested(m, depth-1)
	}
	return total
}

func main() {
	m := make(map[int]int, 10)
	a := m
	for i := 0; i < 10; i++ {
		m[i] = 1
	}
	println(len(a))
	count, sum := 0, 0
	for _, v := range m {
		if count == 0 {
			for k := range a {
				a[k] = 3
			}
		}
		count++
		sum += v
	}
	println(count, sum, len(m), nested(m, 2))
	count = 0
	for k := range a {
		delete(m, k)
		delete(m, k)
		count++
	}
	println(count, len(m))
	for i := 0; i < 100; i++ {
		m[i] = i
		delete(a, i)
	}
	for i := 0; i < 4; i++ {
		m[i] = i
	}
	count = 0
	for range m {
		clear(a)
		count++
	}
	println(count, len(m))
	for i := 0; i < 4; i++ {
		m[i] = i
	}
	old := 0
	for k, v := range m {
		if k < 4 {
			old++
			delete(a, k)
			for i := 0; i < 4; i++ {
				delete(a, i)
			}
			m[k+4] = v + 4
		}
	}
	println(old, len(a))
	for i := 0; i < 5; i++ {
		for range m {
			count++
			break
		}
	}
	println(count)
	clear(m)
	clear(a)
	var empty map[int]int
	delete(empty, 9)
	clear(empty)
	for range empty {
		count++
	}
	println(count, len(m), len(empty))
	z := 0.0
	floats := map[float64]int{z: 1}
	floats[-z] = 2
	for k, v := range floats {
		println(1/k < 0, v, len(floats))
	}
	delete(floats, z)
	println(len(floats))
}
