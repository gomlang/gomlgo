package main

import "math"

type Single float32
type Double float64

func narrow(a, b, c Single) {
	println(math.Float32bits(float32(min(a))), math.Float32bits(float32(max(a))))
	println(math.Float32bits(float32(min(a, b))), math.Float32bits(float32(max(a, b))))
	println(math.Float32bits(float32(min(a, b, c))), math.Float32bits(float32(max(a, b, c))))
	println(math.Float32bits(float32(min(c, a, b, 1))), math.Float32bits(float32(max(c, a, b, -1))))
}

func wide(a, b, c Double) {
	println(math.Float64bits(float64(min(a))), math.Float64bits(float64(max(a))))
	println(math.Float64bits(float64(min(a, b))), math.Float64bits(float64(max(a, b))))
	println(math.Float64bits(float64(min(a, b, c))), math.Float64bits(float64(max(a, b, c))))
	println(math.Float64bits(float64(min(c, a, b, 1))), math.Float64bits(float64(max(c, a, b, -1))))
}

func main() {
	for _, i := range []uint32{0, 1 << 31, 1, 0x7f800000, 0xff800000, 0x7f800001, 0x7fc00001, 0xff800003, 0xffc00007} {
		x := Single(math.Float32frombits(i))
		y := Single(math.Float32frombits(0xff800003))
		narrow(x, y, -1.5)
		narrow(1.25, x, y)
		narrow(y, -1.5, x)
	}
	for _, i := range []uint64{0, 1 << 63, 1, 0x7ff0000000000000, 0xfff0000000000000, 0x7ff0000000000001, 0x7ff8000000000001, 0xfff0000000000003, 0xfff8000000000007} {
		x := Double(math.Float64frombits(i))
		y := Double(math.Float64frombits(0xfff0000000000003))
		wide(x, y, -1.5)
		wide(1.25, x, y)
		wide(y, -1.5, x)
	}
}
