package main

type number int
type point struct{ X int }
type record struct {
	N   int
	Key any
}

func badComparison() {
	defer func() { println(recover() != nil) }()
	r := record{1, []int{3}}
	var x any = r
	println(x == r)
}

func main() {
	n := 7
	var x any = n
	println(x == 7, 7 == x, n == x, x != number(n), x != int64(n), x != nil)
	println(any(number(n)) == number(n), any(number(n)) != n)
	switch x {
	case 7:
		println(1)
	default:
		println(0)
	}
	switch n {
	case x:
		println(2)
	default:
		println(0)
	}
	var p *int
	var i any = p
	println(i == nil, i == p, p == i, p == nil)
	switch i {
	case nil:
		println(0)
	case p:
		println(3)
	}
	a := point{4}
	var boxed any = a
	println(boxed == a, a == boxed, boxed != point{2})
	println(any('a') == 'a', any("hi") == "hi", any(3.5) == 3.5, any(true) == true)
	r := record{1, []int{3}}
	var y any = r
	println(y == record{2, []int{3}})
	badComparison()
}
