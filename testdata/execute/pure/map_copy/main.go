package main

import (
	"iter"
	"maps"
)

type key string
type entries map[key][]int
type named map[key]int

var initial = maps.Clone(named{"x": 3})

func clone[M ~map[K]V, K comparable, V any](data M) M {
	return maps.Clone(data)
}

func collect[K comparable, V any](seq iter.Seq2[K, V]) map[K]V {
	return maps.Collect(seq)
}

func pairs(yield func(key, int) bool) {
	yield("x", 1)
	yield("y", 2)
	yield("x", 3)
}

func catch(f func()) {
	defer func() {
		if v := recover(); v != nil {
			if e, ok := v.(error); ok {
				println("caught", e.Error())
			} else {
				println("caught", v.(string))
			}
		}
	}()
	f()
}

func main() {
	println("init", initial["x"])
	input := entries{"first": {1}, "second": {2}}
	output := clone(input)
	output["first"][0] = 4
	delete(output, "second")
	output["third"] = []int{3}
	println("clone", len(input), input["first"][0], input["second"][0], len(output), output["third"][0])
	target := map[key][]int{"first": {0}, "fourth": {4}}
	copyInto := maps.Copy[map[key][]int, entries]
	copyInto(target, input)
	target["second"][0] = 5
	println("copy", len(target), target["first"][0], input["second"][0], target["fourth"][0])
	original := named{"x": 0, "z": 9}
	maps.Insert(original, pairs)
	data := collect(maps.All(original))
	delete(original, "z")
	println("insert", len(original), original["x"], original["y"], len(data), data["z"])
	fromSeq := maps.Collect[key, int]
	direct := fromSeq(pairs)
	println("collect", len(direct), direct["x"], direct["y"])
	var empty named
	maps.Copy(empty, empty)
	maps.Insert(empty, maps.All(empty))
	println("empty", maps.Clone(empty) == nil, maps.Clone(named{}) == nil, maps.Collect(maps.All(empty)) == nil)
	catch(func() { maps.Copy(empty, direct) })
	catch(func() { maps.Insert(empty, pairs) })
	catch(func() {
		maps.Insert(original, func(yield func(key, int) bool) {
			yield("x", 6)
			panic("iterator panic")
		})
	})
	println("partial", original["x"])
	var late func(key, int) bool
	maps.Insert(original, func(yield func(key, int) bool) {
		late = yield
	})
	catch(func() { late("x", 7) })
	println("guard", original["x"])
	zero := 0.0
	nan := zero / zero
	values := map[float64]int{}
	values[nan] = 4
	values[nan] = 5
	cloned := maps.Clone(values)
	maps.Copy(cloned, values)
	collected := maps.Collect(maps.All(cloned))
	sum := 0
	for _, v := range collected {
		sum += v
	}
	println("nan", len(values), len(cloned), len(collected), sum)
}
