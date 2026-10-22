package main

type Signed int64
type Unsigned uint64
type Narrow float32

func narrow[T ~int | ~int8 | ~int16 | ~int32 | ~int64 | ~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 | ~uintptr](value T) float32 {
	return float32(value)
}

func main() {
	u := uint64(1<<63 + 1<<39)
	println(float32(u-1) == 0x1p63, float32(u) == 0x1p63, float32(u+1) == 0x1.000002p63)
	u = 1<<63 + 3<<39
	println(float32(u-1) == 0x1.000002p63, float32(u) == 0x1.000004p63, float32(u+1) == 0x1.000004p63)
	s := int64(1<<62 + 1<<38)
	println(float32(s-1) == 0x1p62, float32(s) == 0x1p62, float32(s+1) == 0x1.000002p62)
	println(float32(-s+1) == -0x1p62, float32(-s) == -0x1p62, float32(-s-1) == -0x1.000002p62)
	s = 1<<62 + 3<<38
	println(float32(s-1) == 0x1.000002p62, float32(s) == 0x1.000004p62, float32(s+1) == 0x1.000004p62)
	println(float32(-s+1) == -0x1.000002p62, float32(-s) == -0x1.000004p62, float32(-s-1) == -0x1.000004p62)
	smax := int64(1<<63 - 1)
	smin := int64(-1 << 63)
	umax := uint64(1<<64 - 1)
	println(float32(smax) == 0x1p63, float32(smin) == -0x1p63, float32(umax) == 0x1p64)
	println(float64(smax) == 0x1p63, float64(smin) == -0x1p63, float64(umax) == 0x1p64)
	u = 1<<63 + 1<<39 + 1
	s = 1<<62 + 1<<38 + 1
	println(float32(float64(u)) == 0x1p63, float32(float64(s)) == 0x1p62)
	println(float32(u) != float32(float64(u)), float32(s) != float32(float64(s)))
	println(float32(int(s)) == 0x1.000002p62, float32(uint(u)) == 0x1.000002p63, float32(uintptr(u)) == 0x1.000002p63)
	i8, u8 := int8(-128), uint8(255)
	i16, u16 := int16(-32768), uint16(65535)
	println(float32(i8) == -128, float32(u8) == 255, float32(i16) == -32768, float32(u16) == 65535)
	i32, u32 := int32(1<<30+1<<6), uint32(1<<31+1<<7)
	println(float32(i32-1) == 0x1p30, float32(i32) == 0x1p30, float32(i32+1) == 0x1.000002p30)
	println(float32(-i32+1) == -0x1p30, float32(-i32) == -0x1p30, float32(-i32-1) == -0x1.000002p30)
	println(float32(u32-1) == 0x1p31, float32(u32) == 0x1p31, float32(u32+1) == 0x1.000002p31)
	println(float32(Signed(s)) == 0x1.000002p62, float32(Unsigned(u)) == 0x1.000002p63)
	println(Narrow(s) == 0x1.000002p62, Narrow(u) == 0x1.000002p63)
	println(narrow(Signed(-s)) == -0x1.000002p62, narrow(Unsigned(u)) == 0x1.000002p63)
	println(narrow(i8) == -128, narrow(u8) == 255, narrow(i16) == -32768, narrow(u16) == 65535)
	zero := int64(0)
	println(float32(zero) == 0, 1/float32(zero) > 0, float32(-zero) == 0)
	u = (1<<63 + 3<<39)
	println(u > 0, u>>63 == 1, float32(u) == 0x1.000004p63)
	u = (1<<100 + 1<<63) >> 63
	println(u == 1<<37+1)
	i8 = -(127 + 1)
	println(i8-1 == 127, float32(i8) == -128)
	var fraction float32
	fraction = (1.0 / 10)
	println(float64(fraction) == 0.10000000149011612)
}
