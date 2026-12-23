package main

type key int8
type code uint64

func main() {
	big := [...]code{11, 14886173955864302960, 1<<64 - 1, 1 << 63}
	index := make(map[code]int)
	for i, k := range big {
		index[k] = i + 1
	}
	for i, k := range big {
		v, ok := index[k]
		println(index[k], i, v, ok)
		delete(index, k)
		v, ok = index[k]
		println(v, ok, len(index))
	}
	keys := [...]key{-128, -1, 0, 1, 127}
	flags := map[key]bool{-1: false, 0: true}
	labels := map[key]string{-128: "low", 127: "high"}
	ratios := map[key]float64{-1: 3.5, 1: -2.5}
	boxed := map[any]int{key(-1): 3, int8(-1): 4}
	var absent map[key]int
	for _, k := range keys {
		delete(absent, k)
		hit, ok := flags[k]
		value, exists := labels[k]
		println(int(k), hit, ok, flags[k], value, exists, int(ratios[k]*2), absent[k])
		println(boxed[k], boxed[int8(k)])
	}
	values := map[int][2]int{1: {5, 7}}
	for i := 0; i < 3; i++ {
		row, ok := values[i]
		row[0]++
		println(row[0], ok, values[i][0])
	}
}
