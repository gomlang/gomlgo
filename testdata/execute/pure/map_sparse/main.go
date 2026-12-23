package main

func summarize(m map[int][1]int) {
	count, total := 0, 0
	for k, v := range m {
		count++
		total += k + v[0]
		v[0] = -1
	}
	println(len(m), count, total)
}

func main() {
	m := make(map[int][1]int)
	for i := 0; i < 321; i++ {
		m[i] = [1]int{i}
	}
	for i := 0; i < 321; i++ {
		if i != 63 && i != 64 && i != 128 && i != 319 && i != 320 {
			delete(m, i)
		}
	}
	summarize(m)
	for i := 0; i < 65; i++ {
		m[i+500] = [1]int{i}
	}
	summarize(m)
	count := 0
	for k := range m {
		delete(m, k)
		count++
	}
	println(count, len(m))
	summarize(m)
	for i := 0; i < 325; i++ {
		m[i] = [1]int{i}
	}
	v := m[64]
	v[0] = -1
	summarize(m)
	clear(m)
	m[1] = [1]int{9}
	summarize(m)
}
