package main

type record struct{ X int }

func rhs(n int) int {
	println("rhs", n)
	return n
}

func attempt(n, i int, huge uint64) {
	a := [1]int{}
	s := make([]int, 1)
	b := make([]bool, 1)
	p := (*int)(nil)
	q := (*record)(nil)
	var first int
	defer func() { println(n, first, recover() != nil) }()
	switch n {
	case 0:
		a[i] = rhs(n)
	case 1:
		s[i] = rhs(n)
	case 2:
		b[i] = rhs(n) > 0
	case 3:
		_ = &a[i]
	case 4:
		_ = &s[i]
	case 5:
		*p = rhs(n)
	case 6:
		q.X = rhs(n)
	case 7:
		first, s[i] = 7, rhs(n)
	case 8:
		first, *p = 8, rhs(n)
	case 9:
		s[i] += rhs(n)
	case 10:
		s[huge] = rhs(n)
	case 11:
		_ = &*p
	case 12:
		xs := []record{{}}
		xs[i].X = rhs(n)
	case 13:
		xs := [1][1]int{}
		xs[i][0] = rhs(n)
	case 14:
		s[i] = s[0]
	case 15:
		a[i], first = rhs(n), 25
	case 16:
		first, s[i] = rhs(n), s[i]
	}
}

func main() {
	for n := 0; n <= 16; n++ {
		attempt(n, 1, ^uint64(0))
		attempt(n, -1, ^uint64(0))
	}
}
