package main

func divide() {
	x, y := int16(-128), int16(2)
	for i := 0; i < 3; i++ {
		y--
		x /= y
		println(x)
	}
	println(x)
}

func recovered() {
	defer func() { println(recover() != nil) }()
	divide()
}

func main() {
	recovered()
	x, n := int64(-1), int8(1)
	for i := 0; i < 3; i++ {
		n--
		x >>= n
	}
	println(x)
}
