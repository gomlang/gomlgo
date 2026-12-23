package main

type table map[int]int

func counter(n int) (*int, func(int) int) {
	return &n, func(step int) int {
		n += step
		return n
	}
}

func create(n int) (*table, func() table) {
	m := table{0: n}
	defer func() { m[1] = n + 1 }()
	return &m, func() table { return m }
}

func recursive(n int) func(int) int {
	var f func(int) int
	f = func(depth int) int {
		if depth == 0 {
			return n
		}
		return f(depth-1) + 1
	}
	return f
}

func main() {
	p, add := counter(12)
	result := add(3)
	println(result, *p)
	*p = 40
	result = add(2)
	println(result, *p)
	q, get := create(7)
	prior := get()
	*q = table{0: 9}
	get()[1] = 13
	println(prior[0], prior[1], (*q)[0], (*q)[1])
	var ptrs [4]*table
	var funcs [4]func() int
	sum := 0
	for i := 0; i < 500; i++ {
		data := table{0: i}
		read := func() int { return data[0] + i }
		slot := i % 4
		ptrs[slot] = &data
		funcs[slot] = read
		sum += read()
	}
	seen := map[*table]int{}
	for i, p := range ptrs {
		seen[p] = i
		*p = table{0: i + 10}
	}
	for i, p := range ptrs {
		println(seen[p], (*p)[0], funcs[i]())
	}
	println(sum, len(seen), add(1), recursive(20)(4))
}
