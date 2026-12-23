package main

func trigger() {
	defer func() { (println)((recover)().(string)) }()
	((panic)("direct"))
	_ = make(chan [65536]byte)
}

func scheduled() {
	defer (println)("done")
	defer func() { (println)((recover)().(string)) }()
	defer (panic)("deferred")
}

func main() {
	c := (make)(chan int)
	go (close)(c)
	n, ok := <-c
	(println)(n, ok)
	trigger()
	scheduled()
}
