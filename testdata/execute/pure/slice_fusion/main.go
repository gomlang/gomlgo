package main

type word int16
type pair struct{ a, b int }

func rhs() word {
	println("rhs")
	return 11
}

func at(values []word, index int) {
	values[index] = rhs()
}

func trap(values []word, index int) {
	defer func() {
		if recover() != nil {
			println("caught")
		}
	}()
	at(values, index)
}

func main() {
	words := make([]word, 5)
	f := make([]float64, 5)
	names := []string{"a", "b", "c", "d", "e"}
	array := [5]pair{}
	p := array[1:]
	sum := 0
	for i := 0; i < len(p); i++ {
		words[i] = word(i * 2)
		names[i] = names[i+1]
		f[i] = float64(words[i]) + 0.5
		p[i] = pair{int(f[i]), i}
		sum += p[i].a
		ptr := &names[i]
		println(names[i], *ptr, f[i], p[i].b)
	}
	println(words[2], sum, array[3].a)
	trap(nil, 1)
	trap(words, -2)
	trap(words, 1)
	println(words[1])
}
