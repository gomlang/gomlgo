package main

func main() {
	x := uint64(0x80ff7f00)
	var y int32
	for i := 0; i < 24000; i++ {
		y += int32(int8(x)) + int32(uint16(i))
		x = uint64(uint32(y)) + uint64(float32(x))/2
	}
	println(x, y)
}
