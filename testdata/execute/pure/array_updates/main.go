package main

type data [64]int
type item struct {
	code int
	name string
}
type records [32]item

var global data

func save(value data) data {
	value[0]++
	return value
}

func observe(values data) {
	println(values[0], values[1], values[63])
}

func main() {
	a := data{}
	s := a[:]
	ptr := &s[1]
	for i := range a {
		a[i] = i * 3
	}
	x := a
	y := save(x)
	defer observe(a)
	*ptr = 17
	a[0] = 23
	println(s[0], s[1], x[0], x[1], y[0], y[1])
	holder := any(a)
	z := [64]int(a)
	m := map[data]data{a: a}
	global = a
	s[0] = 45
	*ptr = 36
	global[0] = 55
	key := holder.(data)
	stored, ok := m[key]
	println(key[0], stored[1], ok, z[0], global[0], global[1], a[1])
	for i, v := range a {
		if i == 0 {
			a[63] = 999
			a[1] = -1
		}
		if i == 63 || i == 1 {
			println(v, a[i])
		}
	}
	a = y
	*ptr = 37
	println(s[0], s[1], x[1], y[1])
	p := new(data)
	p[5] = 29
	p[6] = 31
	snapshot := *p
	p[5] = 43
	println(p[5], snapshot[5], snapshot[6])
	var rows records
	for i := range rows {
		rows[i] = item{i, "old"}
	}
	field := &rows[2].name
	before := rows
	*field = "new"
	rows[1].code++
	println(rows[2].name, before[2].name, rows[1].code, before[1].code)
	nested := [24]data{4: a}
	nested[4][1] = 51
	original := nested
	nested[4][1] = 52
	println(nested[4][1], original[4][1], a[1])
}
