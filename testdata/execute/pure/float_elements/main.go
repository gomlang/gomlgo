package main

type small float32

func main() {
	a := make([]small, 6)
	b := make([]float64, 6)
	c := make([]complex64, 6)
	var zero float64
	for i := 0; i < len(a); i++ {
		a[i] = small(i) * 1.75
		b[i] = float64(a[i]) + 0.25
		c[i] = complex(float32(a[i]), float32(b[i]))
		p := &a[i]
		b[i] += float64(*p)
	}
	b[0], b[1] = -zero, zero/zero
	for i := 0; i < len(a); i++ {
		a[i] = small(b[i])
		println(a[i], b[i], c[i], a[i] != a[i], b[i] != b[i])
	}
	println(1/a[0], 1/b[0])
}
