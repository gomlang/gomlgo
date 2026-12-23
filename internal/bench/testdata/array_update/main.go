package main

func main() {
	var a [4096]int
	s := a[:]
	sum := 0
	for i := 1; i < len(a); i++ {
		a[i] = a[i-1] + 2
		sum += a[i]
	}
	for i := 1; i < len(s); i++ {
		s[i] = s[i-1] + 2
		sum += s[i]
	}
	println(sum, a[len(a)-1])
}
