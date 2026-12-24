package main

type index int16
type tally int8

var calls int

func next() index {
	calls++
	return index(calls % 2)
}

func fail() tally {
	panic("increment")
}

func stop(m map[index]tally) {
	defer func() { println(recover() != nil, calls, m[1]) }()
	m[next()] += fail()
}

func absent() {
	defer func() { println(recover() != nil, calls) }()
	var m map[index]tally
	m[next()]++
}

func main() {
	m := map[index]tally{0: -128, 1: 127}
	m[next()]++
	m[next()]--
	println(m[0], m[1], calls)
	stop(m)
	absent()
	for i := 0; i < 200; i++ {
		k := index(i % 5)
		m[k]++
		m[k] += 1
		m[k]--
	}
	for i := 0; i < 5; i++ {
		println(m[index(i)])
	}
	floats := map[int]float64{0: 1.5}
	floats[0]++
	floats[1]--
	boxed := map[any]int{index(1): 12, 1: 100}
	boxed[index(1)]++
	boxed[1]--
	println(int(floats[0]*2), int(floats[1]), boxed[index(1)], boxed[1])
}
