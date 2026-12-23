package main

func out(x float64) {
	println(x, int8(x), uint8(x), int16(x), uint16(x), int32(x), uint32(x), int64(x), uint64(x), int(x), uint(x))
}

func small(x float32) {
	println(int8(x), uint8(x), int16(x), uint16(x), int32(x), uint32(x), int64(x), uint64(x))
}

func main() {
	z := 0.0
	for _, x := range []float64{
		0, 0.75, -0.99, 17.99, -17.99, 1<<31 + 1, 1<<32 + 1, 1<<40 + 1,
		1 << 55, 1 << 63, 1<<63 + 4096, 1<<64 - 2048, 1 << 64, -1<<63 - 4096,
		1e140, -1e140, z / z, 1 / z, -1 / z, 0x1p-1022,
	} {
		out(x)
		small(float32(x))
	}
}
