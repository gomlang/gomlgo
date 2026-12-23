package main

type signal complex128

func main() {
	var a []complex64
	b := make([]signal, 0, 32)
	for i := 0; i < 24; i++ {
		x := complex(float32(i), -float32(i+2))
		a = append(a, x)
		b = append(b, signal(x))
	}
	n := copy(a[2:], a[1:])
	m := copy(b[1:12], b[2:13])
	p := (*[3]signal)(b[2:])
	snapshot := [3]signal(b[2:])
	p[1] = 8 + 7i
	println(n, m, snapshot[1] == 4-6i, &p[1] == &b[3], b[3] == 8+7i)
	a = append(a[:14], a[2:15]...)
	b = append(b, b[2:5]...)
	ptr := &a[3]
	*ptr += 7 - 3i
	clear(a[4:10])
	clear(b[5:16])
	println(*ptr == 9-7i, b[25] == 8+7i, len(a), len(b))
	var sum complex128
	for i := 0; i < len(a); i++ {
		a[i] += 2 + 3i
		b[i] += signal(a[i])
		sum += complex128(b[i])
	}
	println(int(real(sum)), int(imag(sum)), a[5] == 2+3i, b[8] == 2+3i)
}
