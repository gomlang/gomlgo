package main

type sequence [48]int

type record struct {
	first, second sequence
}

func observe(a sequence) {
	println(a[0], a[3], a[47])
}

func replace(a *sequence) int {
	a[3] = 90
	return 3
}

func caught(a sequence, i int) {
	defer func() {
		if recover() != nil {
			println("caught")
		}
	}()
	println(a[i-1])
}

func main() {
	var a sequence
	a[0] = 31
	for i := 1; i < len(a); i++ {
		a[i] = a[i-1] + i
	}
	observe(a)
	item := record{a, a}
	original := a
	s := a[:]
	for i := 0; i < 3; i++ {
		a[i] = s[i] + item.first[2*i]
		item.second[i] = a[i]
	}
	println(item.first[1], item.second[1], original[1], s[1])
	println(a[replace(&a)], a[3])
	defer observe(a)
	a[47] = item.first[47] + 1
	s[3]++
	observe(a)
	caught(a, 0)
	caught(a, 49)
}
