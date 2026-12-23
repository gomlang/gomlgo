package main

type getter interface{ Get() int }
type number int
type values []any

func (x number) Get() int { return int(x) }

func unpack() (values, any, any) {
	return values{false}, 4, "last"
}

func extend[T any](xs []any, x T) []any {
	return append(xs, x)
}

func main() {
	var empty values
	println(append(empty) == nil)
	xs := values{1}
	xs = append(xs, "test", 2.0, nil, (*int)(nil))
	xs = append(xs, []any{true, 3}...)
	for _, v := range xs {
		switch t := v.(type) {
		case int:
			println(1, t)
		case float64:
			println(2, t)
		case string:
			println(3, t)
		case nil:
			println(4)
		case *int:
			println(5, t == nil)
		case bool:
			println(6, t)
		default:
			println(7)
		}
	}
	var ss []getter
	ss = append(ss, number(5), number(8))
	println(ss[0].Get(), ss[1].Get())
	var g getter = ss[1]
	xs = append(empty, g)
	xs = extend(xs, number(11))
	println(xs[0].(number), xs[1].(getter).Get())
	xs = append(unpack())
	println(xs[0].(bool), xs[1].(int), xs[2].(string))
	ch := make(chan int, 1)
	r := append([]<-chan int{}, ch, nil)
	ch <- 17
	println(<-r[0], r[1] == nil)
}
