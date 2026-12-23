package main

type access struct {
	target *map[int]int
	value  *int
	read   func() int
}

func publish(out chan access) {
	defer close(out)
	for i := 0; i < 12; i++ {
		n := i
		m := map[int]int{0: i}
		out <- access{&m, &n, func() int { return n + m[0] }}
	}
}

func main() {
	out := make(chan access, 2)
	go publish(out)
	var saved [12]access
	count := 0
	for a := range out {
		saved[count] = a
		count++
	}
	total := 0
	for i, a := range saved {
		total += a.read()
		*a.target = map[int]int{0: i + 10}
		*a.value = i + 20
		total += a.read()
	}
	println(count, total, saved[0].read(), saved[count-1].read())
}
