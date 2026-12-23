package main

type Count uint16

func count[T ~uint16](n T) T {
	var sum T
	for i := range n {
		n--
		if i&1 == 0 {
			continue
		}
		sum += n + i
	}
	return sum
}

func main() {
	for n := int8(-1); n < 5; n++ {
		var last int8 = -1
		for last = range n {
			if last == 2 {
				break
			}
		}
		println(n, last)
	}
	println(count(Count(9)))
	value := "a"
	for i := range 4 {
		if i > 0 && i < 3 {
			value += "b"
		}
	}
	println(value)
}
