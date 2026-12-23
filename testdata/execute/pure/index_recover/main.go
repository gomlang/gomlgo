package main

func check(i int, j uint64, n int) {
	defer func() { println(n, recover() != nil) }()
	xs := make([]int, 2)
	ys := [2]int{}
	s := "ab"
	b := make([]bool, 2)
	switch n {
	case 0:
		println(xs[i])
	case 1:
		xs[i] = 1
	case 2:
		println(ys[i])
	case 3:
		ys[i] = 1
	case 4:
		println(s[i])
	case 5:
		println(len(s[i:]))
	case 6:
		println(len(xs[:i]))
	case 7:
		println(len(ys[i:]))
	case 8:
		println(len(xs[0:1:i]))
	case 9:
		println(xs[j])
	case 10:
		xs[j] = 1
	case 11:
		println(s[j])
	case 12:
		println(b[j])
	case 13:
		b[j] = true
	case 14:
		println(len(s[j:]))
	case 15:
		println(len(xs[:j]))
	case 16:
		println(cap(make([]int, 0, i)))
	case 17:
		println(len(make([]int, j)))
	case 18:
		println(len(make([]byte, 0, j)))
	case 19:
		println(len(make([]bool, i)))
	case 20:
		println(len(make([]string, 2, 1-i-1)))
	case 21:
		p := &xs[i]
		println(*p)
	}
}
func main() {
	for i := 0; i <= 21; i++ {
		check(-1, ^uint64(0), i)
	}
}
