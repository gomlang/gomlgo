package main

type failure string

func (f failure) Error() string { return string(f) }

type wrap struct{ error }
type nested struct{ *wrap }

func runtimeFault() (err error) {
	defer func() { err = recover().(error) }()
	zero := 0
	println(1 / zero)
	return nil
}

func message(err error) {
	f := err.Error
	g := error.Error
	println(err.Error(), f(), g(err))
}

func main() {
	w := wrap{runtimeFault()}
	n := nested{&w}
	f := n.Error
	g := nested.Error
	h := (*nested).Error
	message(n)
	println(n.Error(), f(), g(n), h(&n))
	w.error = failure("changed")
	message(&n)
	println(n.Error(), f(), g(n), h(&n))
}
