package main

import "bytes"

func main() {
	data := bytes.Repeat([]byte{65, 66}, 1<<17)
	for i := 0; i < 3; i++ {
		println(len(data), bytes.IndexByte(data, 'C'), data[0])
	}
}
