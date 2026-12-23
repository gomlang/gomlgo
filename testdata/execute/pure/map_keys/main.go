package main

type number int
type named [1]int
type alias = [1]int
type pair[T any] struct{ K T }
type record struct {
	F  float64
	ID int
}

func deferredDelete(m map[any]int) {
	defer delete(m, 7)
	defer delete(m, nil)
	defer delete(m, "s")
}

func badKey() {
	defer func() { println(recover() != nil) }()
	var m map[[2]any]int
	zero := 0.0
	key := [2]any{zero / zero, []int{1}}
	_ = m[key]
}

func main() {
	m := map[any]int{[1]int{7}: 12, struct{ X int }{1}: 11, named{7}: 42, number(6): 2, int(6): 3}
	println(len(m), m[[1]int{7}], m[alias{7}], m[named{7}], m[struct{ X int }{1}], m[number(6)], m[int(6)])
	m[pair[int]{2}] = 31
	println(m[pair[int]{2}])
	var a any = [1]int{1}
	var b any = [1]int{1}
	println(a == b, a == any(named{1}))
	delete(m, [1]int{7})
	delete(m, number(6))
	println(len(m), m[alias{7}], m[named{7}], m[int(6)])
	clear(m)
	m[nil], m["s"], m[7] = 1, 2, 3
	println(len(m), m[nil], m["s"], m[7])
	deferredDelete(m)
	println(len(m), m[nil], m["s"], m[7])
	zero := 0.0
	nan := zero / zero
	m[11] = 42
	m[[1]int{11}] = 43
	for i := 0; i < 128; i++ {
		m[nan] = i
		m[complex(nan, zero)] = i
		m[complex(zero, nan)] = i
		m[record{nan, 0}] = i
		m[[1]float64{nan}] = i
	}
	delete(m, nan)
	_, ok := m[nan]
	total := 0
	for _, n := range m {
		total += n
	}
	println(len(m), total, ok, m[11], m[[1]int{11}])
	delete(m, 11)
	delete(m, [1]int{11})
	m[record{zero, 1}] = 5
	m[record{-zero, 1}] = 7
	println(len(m), m[record{zero, 1}])
	clear(m)
	println(len(m))
	badKey()
}
