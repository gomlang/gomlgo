package main

import (
	"errors"
	"runtime"
	"strconv"
	"sync/atomic"
)

type textError interface{ Error() string }
type detail interface {
	textError
	Extra() int
}
type localError int

func (localError) Error() string { return "local" }
func (e localError) Extra() int  { return int(e) }

func checkError(v any) {
	err, ok := v.(error)
	msg, has := v.(interface{ Error() string })
	named, matches := v.(textError)
	_, extra := v.(detail)
	println(ok, has, matches, extra)
	if ok && has && matches {
		println(err.Error() == msg.Error(), err.Error() == named.Error(), v == err)
	}
}

func missingDetail(v any) {
	defer func() { println(recover().(runtime.Error).Error()) }()
	_ = v.(detail)
}

func compareMixed(a, b any) {
	defer func() { println(recover() != nil) }()
	println(a == b)
}

func main() {
	var failures, numbers, strings, bytes atomic.Value
	e := errors.New("marker")
	failures.Store(e)
	checkError(failures.Load())
	missingDetail(failures.Load())
	_, err := strconv.Atoi("invalid")
	var parsed atomic.Value
	parsed.Store(err)
	checkError(parsed.Load())
	_, isNumber := parsed.Load().(*strconv.NumError)
	println(isNumber)
	checkError(localError(4))
	checkError(123)

	numbers.Store([]int{3, 5, 7})
	strings.Store([]string{"a", "b"})
	bytes.Store([]byte{5, 8})
	ints, ok := numbers.Load().([]int)
	_, wrong := numbers.Load().([]string)
	text, valid := strings.Load().([]string)
	data, found := bytes.Load().([]byte)
	println(ok, wrong, valid, found)
	if ok && valid && found {
		println(len(ints), ints[1], text[1], data[0])
	}
	switch values := numbers.Load().(type) {
	case []int:
		println(len(values))
	default:
		println(0)
	}
	compareMixed(numbers.Load(), any([]int{}))
	compareMixed(any([]int{}), numbers.Load())
	compareMixed(numbers.Load(), strings.Load())
	var zero []int
	numbers.Store(zero)
	empty, ok := numbers.Load().([]int)
	println(ok, empty == nil, numbers.Load() == nil)
	compareMixed(numbers.Load(), any(zero))
}
