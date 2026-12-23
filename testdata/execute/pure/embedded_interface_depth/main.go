package main

type operation interface{ Apply() int }
type number int

func (n number) Apply() int { return int(n) }

type group struct{ operation }

func main() {
	var a operation = number(3)
	for i := 0; i < 11; i++ {
		a = group{a}
	}
	println(a.Apply())
}
