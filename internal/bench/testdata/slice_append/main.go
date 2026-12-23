package main

func main() {
	var a []int
	for i := 0; i < 16384; i++ {
		a = append(a, i)
	}
	println(len(a), a[16383])
}
