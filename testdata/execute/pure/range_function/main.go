package main

func ticks(yield func() bool) {
	for i := 0; i < 3 && yield(); i++ {
	}
}

func numbers(yield func(int) bool) {
	for i := 1; i <= 5; i++ {
		if !yield(i) {
			println("stop", i)
			return
		}
	}
}

func values[T any](data []T) func(func(int, T) bool) {
	return func(yield func(int, T) bool) {
		for i, v := range data {
			if !yield(i, v) {
				return
			}
		}
	}
}

type Seq[T any] func(func(T) bool)
type Yield func(int) bool
type limit int

func (n limit) each(yield Yield) {
	for i := 0; i < int(n); i++ {
		if !yield(i) {
			return
		}
	}
}

func sum[T ~int, F ~func(func(T) bool)](seq F) T {
	var n T
	for i := range seq {
		n += i
	}
	return n
}

func main() {
	count := 0
	for range ticks {
		count++
	}
	println(count)
	var stack []func() int
	for v := range numbers {
		if v == 2 {
			continue
		}
		stack = append(stack, func() int { return v })
		if v == 4 {
			break
		}
	}
	for _, f := range stack {
		println(f())
	}
	input := []string{"a", "b", "c"}
	i := -1
	var v any
	for i, v = range values(input) {
		println(i, v.(string))
	}
	println(i, v.(string))
	m := map[int]string{}
	i = 0
	for i, m[i] = range values(input) {
	}
	println(i, m[0], m[1], len(m))
	for idx := range values(input) {
		println(idx, input[idx])
	}
	for range numbers {
		break
	}
	var seq Seq[int] = numbers
	println(sum[int](seq))
	for n := range limit(3).each {
		println(n)
	}
}
