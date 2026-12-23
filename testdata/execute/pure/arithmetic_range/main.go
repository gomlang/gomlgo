package main

type Index uint16

func product[T ~uint16](n T) T {
	var total T
	for i := range n {
		n--
		total += i * n
	}
	return total
}

func main() {
	println(product(Index(7)), product(uint16(0)))
	n := int8(5)
	last := int8(-1)
	sum := float32(0.0)
	for last = range n {
		n--
		sum += float32(last) * 0.125
		last += 2
	}
	println(n, last, sum)
	for i := range int8(-1) {
		last += i
	}
	for range 3 {
		last++
	}
	println(last)
	x, y := int64(42), int64(1)
	for i := range 3 {
		x /= y - int64(i)
	}
	println(x)
}
