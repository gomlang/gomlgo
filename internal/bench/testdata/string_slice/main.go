package main

func main() {
	x := make([]string, 32000, 64000)
	y := make([]string, 64000)
	sum := 0
	for i := 0; i < 160; i++ {
		x[90] = "hello"
		x[92] = "你好"
		x = append(x[:32000], x[:32000]...)
		sum += copy(y, x)
		sum += len(y[32092])
		clear(x)
	}
	println(len(x), sum)
}
