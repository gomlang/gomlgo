package main

type Number[T ~int] int
type Items []int

func id[T any](value T) T {
	return value
}

func convert[T ~int](value int) T {
	return (T)(value)
}

func factory() func(int) int {
	println("factory")
	return func(x int) int { return x + 1 }
}

func argument() int {
	println("argument")
	return 42
}

func shadow() {
	len := func(x int) int { return x + 1 }
	(println)((len)(4))
}

func main() {
	values := (make)(Items, 1, 4)
	values = (append)(values, []int{3, 4}...)
	(println)((len)(values), (cap)(values), (max)(values[1], values[2]))
	(clear)(values)
	(println)((copy)(values, []int{2, 1}), values[0], values[2])
	m := map[int]int{1: 5}
	(delete)(m, 1)
	(println)((len)(m))
	p := (new)(int)
	q := (new)(values[0])
	(println)(*p, *q)
	x := float64(3)
	z := (complex)(x, 4)
	(println)((real)(z), (imag)(z))
	n := 258
	(println)((int8)(n), (Number[int])(n), (convert[int])(n), (id[int])(n))
	(println)((factory())(argument()))
	shadow()
}
