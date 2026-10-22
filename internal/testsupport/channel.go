package testsupport

import "reflect"

func IntChannel(capacity int, closed bool) any {
	channel := make(chan int, capacity)
	if closed {
		close(channel)
	}
	return reflect.ValueOf(channel)
}

func NilIntChannel() any {
	return reflect.ValueOf((chan int)(nil))
}
