package main

type Byte int8
type Bits uint64

func convert[T ~int8 | ~uint16 | ~int32 | ~uint64](x T) {
	for i := 0; i < 4; i++ {
		small := int8(x)
		u := uint16(small)
		s := int32(u)
		wide := uint64(int64(small))
		x = T(wide + uint64(s) + uint64(i))
		println(small, u, s, wide, x, int16(x), uint32(x), int64(x), uint(x), uintptr(x))
	}
}

func divide(x int, divisor uint16) {
	defer func() {
		if e := recover(); e != nil {
			println(e.(error).Error())
		}
	}()
	for i := 0; i < 2; i++ {
		x = int(int8(x)) / int(int8(divisor))
		println(x)
	}
}

func main() {
	convert(Byte(-127))
	convert(uint16(65535))
	convert(int32(-2147483648))
	convert(Bits(1<<63 + 255))
	divide(-128, 255)
	divide(-128, 256)
}
