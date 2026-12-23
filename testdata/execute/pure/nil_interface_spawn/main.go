package main

type action interface{ apply(int) }

func arg() int {
	println("arg")
	return 1
}

func main() {
	defer func() { println(recover().(error).Error()) }()
	var a action
	go a.apply(arg())
	println("unexpected")
}
