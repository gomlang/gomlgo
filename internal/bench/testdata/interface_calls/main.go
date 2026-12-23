package main

type operation interface{ Apply(int) int }

type increment int
type decrement int

func (n increment) Apply(v int) int { return v + int(n) }
func (n decrement) Apply(v int) int { return v - int(n) }

func apply(op operation, value int) int {
	return op.Apply(value)
}

func main() {
	n := 0
	var op operation
	for i := 0; i < 50000; i++ {
		if i%2 == 0 {
			op = increment(3)
		} else {
			op = decrement(2)
		}
		n = apply(op, n)
	}
	println(n)
}
