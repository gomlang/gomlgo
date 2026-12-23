package main

import (
	"iter"
	"maps"
)

type key string
type row struct {
	count int
}
type entries map[key]row

var initial = maps.Keys(entries{"x": {2}})

func keys[M ~map[K]V, K comparable, V any](data M) iter.Seq[K] {
	return maps.Keys(data)
}

func main() {
	for k := range initial {
		println("init", k)
	}
	data := entries{"x": {1}, "yy": {2}}
	all := maps.All[entries]
	seq := all(data)
	data["zzz"] = row{3}
	total := 0
	for k, v := range seq {
		total += len(k) * v.count
	}
	for k := range keys(data) {
		total += len(k)
	}
	for v := range maps.Values(data) {
		total += v.count
	}
	println("sum", total)
	updated := 0
	for k, v := range seq {
		if v.count == 99 {
			updated++
			continue
		}
		for other := range data {
			if other != k {
				data[other] = row{99}
			}
		}
	}
	println("updates", updated)
	stops := 0
	for range maps.Keys(data) {
		stops++
		break
	}
	maps.Values(data)(func(row) bool {
		stops++
		return false
	})
	println("stops", stops)
	deleted := 0
	for k := range maps.Keys(data) {
		deleted++
		for other := range data {
			if other != k {
				delete(data, other)
			}
		}
	}
	println("deleted", deleted, len(data))
	var empty entries
	for range maps.Values(empty) {
		panic("empty iteration")
	}
	zero := 0.0
	nan := zero / zero
	values := map[float64]int{}
	values[nan] = 1
	values[nan] = 2
	count, sum := 0, 0
	for k, v := range maps.All(values) {
		if k != k {
			count++
		}
		sum += v
	}
	println("nan", count, sum)
}
