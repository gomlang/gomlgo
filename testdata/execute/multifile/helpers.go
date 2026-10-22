package main

import text "strconv"

var seed = 21
var second = record("B")

type Box[T any] struct{ Value T }

func (b Box[T]) Get() T   { return b.Value }
func twice(value int) int { return value * 2 }
func label() string       { return text.Itoa(answer) }
func init()               { trace += "b" }
