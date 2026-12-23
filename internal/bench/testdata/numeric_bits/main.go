package main

func main() {
	bits := uint64(0x8fff1234)
	var total uint64
	for i := 0; i < 60000; i++ {
		bits = (bits<<7 | bits>>57) ^ uint64(i)
		count := (bits & 0xffff) / 37
		total += count % 23
	}
	println(bits, total)
}
