package main

import "maps"

type item []byte
type alias = []rune
type table[K comparable, V any] map[K]V
type method interface{ Value() byte }
type name string

func check(value any) {
	defer func() { println(recover().(error).Error()) }()
	println(value == value)
}

func compareMap() {
	defer func() { println(recover().(error).Error()) }()
	a := map[string]any{"a": []int{4}}
	b := maps.Clone(a)
	println(maps.Equal(a, b))
}

func main() {
	check([]int{})
	check([]byte{})
	check([]rune{})
	check(item{})
	check(alias{})
	check(map[string]any{})
	check(map[uint64][]byte{})
	check([][2]byte{})
	check([]*name{})
	check([]chan (<-chan int){})
	check([]struct{}{})
	check([]struct {
		key  string
		data []byte
	}{})
	check(struct{ data []int }{})
	check([]interface {
		Get() int
		Put(v string) error
	}{})
	check([]interface {
		method
		Len() int
	}{})
	check(func(value int, others ...string) (data []byte, ok bool) { return nil, false })
	check(table[name, []byte]{})
	compareMap()
}
