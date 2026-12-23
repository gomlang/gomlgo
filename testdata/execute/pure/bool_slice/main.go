package main

type flags struct {
	bits [6]bool
}

func mark(b []bool) {
	step := 2
	for i := 0; i < 4; i += step {
		b[i] = true
	}
	for i := 0; i < len(b); i++ {
		if !b[i] {
			b[i] = true
		} else {
			b[i] = false
		}
	}
	for i := 0; i < len(b); i++ {
		chosen := b[i]
		println(i, chosen)
	}
}

func main() {
	literal := []bool{false, true, false, false}
	mark(literal)
	allocated := make([]bool, 4)
	mark(allocated)
	array := [4]bool{false, true, true, true}
	snapshot := array
	mark(array[:])
	println(snapshot[1], array[1])
	f := flags{bits: [6]bool{true, true, false, true, true, true}}
	mark(f.bits[1:5])
	println(f.bits[0], f.bits[1], f.bits[2], f.bits[3], f.bits[4], f.bits[5])
}
