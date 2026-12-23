package fixture

import (
	"strconv"
	"unsafe"
)

type Box[T any] struct {
	Value T
}

func (box Box[T]) Get() T {
	return box.Value
}

var Seed int8 = 1
var Result = Box[int]{Value: int(Seed)}.Get()

func compute(flag bool) int {
	value := Result
	if flag {
		value = 2
	}
	return value
}

var Bidirectional chan (<-chan int)
var SendOnly chan<- <-chan byte
var ReceiveOnly <-chan <-chan int

func shadow(input any) unsafe.Pointer {
	if unsafe, ok := input.(unsafe.Pointer); ok {
		return unsafe
	}
	return nil
}

func commaOK(input map[int]int, channel <-chan int) {
	type flag bool
	var ok flag
	value, ok := input[1]
	var a, b any = (<-channel)
	_, _, _, _ = value, ok, a, b
}

var Parse = parse

func parse(input string) int {
	strconv, _ := strconv.Atoi(input)
	return strconv
}
