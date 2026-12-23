package main

type runtimeFault interface{ RuntimeError() }

type debt int8
type count uint64
type padded struct {
	n    uint64
	tail struct{}
}

func checked(name string) {
	value := recover()
	if err, ok := value.(error); ok {
		_, runtimeError := value.(runtimeFault)
		println(name, runtimeError, err.Error())
	} else {
		println(name, value == nil)
	}
}

func narrow(n debt) {
	defer checked("int8")
	println(cap(make(chan int, n)))
}

func negative16(n int16) {
	defer checked("int16")
	println(cap(make(chan bool, n)))
}

func negative32(n int32) {
	defer checked("int32")
	println(cap(make(chan struct{}, n)))
}

func negative64(n int64) {
	defer checked("int64")
	println(cap(make(chan [0]uint64, n)))
}

func largeUint(n count) {
	defer checked("uint64")
	println(cap(make(chan struct{}, n)))
}

func largeInt(n int) {
	defer checked("int")
	println(cap(make(chan byte, n)))
}

func array(n uint64) {
	defer checked("array")
	println(cap(make(chan [2]uint64, n)))
}

func structure(n int) {
	defer checked("struct")
	println(cap(make(chan padded, n)))
}

func empty(n int) {
	ch := make(chan struct{}, n)
	for i := 0; i < 7; i++ {
		select {
		case ch <- struct{}{}:
		default:
			panic("unexpected full channel")
		}
	}
	println(len(ch), cap(ch))
	<-ch
	close(ch)
	total := 0
	for range ch {
		total++
	}
	_, ok := <-ch
	println(total, len(ch), cap(ch), ok)
}

func main() {
	narrow(-1)
	narrow(5)
	negative16(-1 << 15)
	negative32(-1 << 31)
	negative64(-1 << 63)
	largeUint(1 << 63)
	largeUint(^count(0))
	maximum := int(^uint(0) >> 1)
	largeInt(maximum)
	largeInt(1 << 48)
	array(1 << 44)
	structure(1 << 44)
	empty(maximum)
	u := ^uint32(0)
	println(cap(make(chan [0]uint64, u)))
}
