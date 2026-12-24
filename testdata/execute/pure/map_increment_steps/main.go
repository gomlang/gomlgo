package main

type key int8
type count uint8

func main() {
	m := map[key]count{1: 255}
	for k := key(0); k < 2; k++ {
		m[k]++
		println(m[k])
		m[k]--
	}
	m[3]--
	println(m[0], m[1], m[3])
}
