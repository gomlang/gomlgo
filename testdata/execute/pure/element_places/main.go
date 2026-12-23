package main

type record struct {
	Count  int
	Values [2]uint16
}

func worker(short []int16, data []byte, flags []bool, records []record, done chan bool) {
	short[0] += 11
	short[1] = short[0]
	data[1] = byte(short[1])
	flags[1] = !flags[0]
	records[1] = records[0]
	records[1].Values[1]++
	records[0].Count, records[1].Count = int(short[0]), int(data[1])
	done <- flags[1]
}

func main() {
	short := []int16{-21, 4, 8}
	data := []byte{9, 10}
	flags := make([]bool, 2)
	records := []record{{Count: 1, Values: [2]uint16{3, 4}}, {}}
	done := make(chan bool)
	go worker(short, data, flags, records, done)
	println(<-done, short[0], short[1], data[1], records[0].Count, records[1].Count)
	println(records[0].Values[1], records[1].Values[1])
	ptr := &short[1]
	arr := (*[2]int16)(short[1:])
	println(ptr == &arr[0], &(*[2]byte)(data)[1] == &data[1])
	arr[0] += short[2]
	println(*ptr, arr[0])
	out := make(chan int16, 2)
	out <- 99
	select {
	case short[0] = <-out:
		println(short[0])
	default:
		panic("receive blocked")
	}
	func() {
		defer func() {
			println(recover() != nil, short[0], short[1])
		}()
		i := 9
		short[0], short[i], short[1] = 1, 2, 3
	}()
}
