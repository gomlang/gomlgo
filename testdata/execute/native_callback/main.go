package main

import (
	"os"
	"os/signal"
	"strings"
	"unicode"
)

func callbackPanic() {
	defer func() {
		println("panic", recover() != nil)
	}()
	strings.Map(func(value rune) rune {
		panic("callback")
	}, "x")
}

func nilChannel() {
	var channel chan os.Signal
	signal.Stop(channel)
	signal.Stop(nil)
	defer func() { println("nil channel", recover() != nil) }()
	signal.Notify(channel)
}

func main() {
	delta := rune(1)
	calls := 0
	mapped := strings.Map(func(value rune) rune {
		calls++
		return value + delta
	}, "abc")
	println(mapped, calls)
	println(strings.Map(unicode.ToUpper, "go"))
	parts := strings.FieldsFunc("a,b;c", func(value rune) bool {
		return value == ',' || value == ';'
	})
	println(len(parts), parts[0], parts[1], parts[2])
	callbackPanic()
	nilChannel()
}
