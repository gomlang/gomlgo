package main

func main() {
	sum := 0
	for i := 0; i < 1024; i++ {
		index := i % 65536
		bytes := make([]byte, 65536)
		flags := make([]bool, 65536)
		values := make([]int, 2048)
		bytes[index] = byte(i)
		flags[index] = i%2 == 0
		values[i] = i
		if flags[index] {
			sum += int(bytes[index]) + values[i]
		}
	}
	println(sum)
}
