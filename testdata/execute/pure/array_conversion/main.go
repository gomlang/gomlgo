package main

type pair [2]int

type container struct {
	data [5]int
}

func tooShort(s []int, pointer bool) {
	defer func() { println(recover() != nil) }()
	if pointer {
		_ = (*[2]int)(s)
	} else {
		_ = [2]int(s)
	}
}

func bounds(p *pair, index int) {
	defer func() { println(recover() != nil) }()
	p[index]++
}

func take[T any](s []T) *[2]T {
	return (*[2]T)(s)
}

func main() {
	s := []int{1, 2, 3, 4, 5}
	copied := pair(s[1:])
	p := (*pair)(s[1:])
	q := take(s[1:])
	p[0]++
	println(copied[0], s[1], p[0], q[0], &q[0] == &s[1])
	saved := *p
	*p = pair{7, 8}
	println(saved[0], saved[1], s[0], s[1], s[2], s[3])
	v := p[1:]
	v[0] = 12
	println(len(v), cap(v), s[2], &v[0] == &s[2])
	keys := map[*pair]int{p: 42}
	println(keys[(*pair)(s[1:3])], keys[(*pair)(s[:2])])
	s = append(s, 6)
	p[0] = 99
	println(s[1], q[0])
	c := container{[5]int{10, 11, 12, 13, 14}}
	original := c
	partial := (*[2]int)(c.data[2:])
	*partial = [2]int{21, 22}
	println(original.data[2], c.data[2], c.data[3], c.data[4], &c.data == (*[5]int)(c.data[:]))
	c.data = [5]int{1, 2, 3, 4, 5}
	println(partial[0], partial[1])
	whole := (*[2]int)(partial[:])
	println(whole == partial)
	b := make([]bool, 4)
	x := (*[2]bool)(b[1:])
	*x = [2]bool{true, false}
	b[2] = true
	y := *x
	println(b[1], y[0], y[1])
	var nils []int
	empty := make([]int, 0)
	println((*[0]int)(nils) == nil, (*[0]int)(empty) == nil, len([0]int(nils)))
	tooShort(s[:1], false)
	tooShort(s[:1], true)
	bounds(p, 2)
}
